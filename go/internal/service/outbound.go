package service

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/isksss/java-go-api-benchmark/go/internal/apperr"
	"github.com/isksss/java-go-api-benchmark/go/internal/auth"
	"github.com/isksss/java-go-api-benchmark/go/internal/model"
)

// OrderCreate は A14 の入力（検証済み）。
type OrderCreate struct {
	OrderInsert
	Lines []OrderLineInsert
}

// CreateOrder は A14 出荷指示登録。
func (s *Service) CreateOrder(ctx context.Context, p *auth.Principal, in OrderCreate) (model.OutboundOrder, error) {
	if err := checkWarehouse(p, in.WarehouseID); err != nil {
		return model.OutboundOrder{}, err
	}
	var order model.OutboundOrder
	err := s.tx(ctx, func(q Queries) error {
		itemIDs := make([]int64, len(in.Lines))
		for i, l := range in.Lines {
			itemIDs[i] = l.ItemID
		}
		refs, err := checkRefs(ctx, q, in.WarehouseID, in.OwnerID, uniqueInt64(itemIDs), "")
		if err != nil {
			return err
		}
		details := refs.details
		for i, l := range in.Lines {
			if !refs.itemOK(l.ItemID, in.OwnerID) {
				details = append(details, apperr.Detail{Field: fmt.Sprintf("lines[%d].itemId", i), Reason: "INVALID_REFERENCE"})
			}
		}
		if len(details) > 0 {
			return apperr.InvalidReference(details)
		}
		orderID, err := q.InsertOrder(ctx, in.OrderInsert)
		if IsUniqueViolation(err) {
			return apperr.Duplicate(apperr.One("orderNo", "DUPLICATE_VALUE"))
		}
		if err != nil {
			return err
		}
		if err := q.InsertOrderLines(ctx, orderID, in.Lines); err != nil {
			return err
		}
		order, err = loadOrder(ctx, q, orderID)
		return err
	})
	return order, err
}

// BulkCreateOrders は A15 出荷指示一括登録。全件成功か全件失敗。
func (s *Service) BulkCreateOrders(ctx context.Context, p *auth.Principal, orders []OrderCreate) (model.BulkResponse, error) {
	for _, o := range orders {
		if err := checkWarehouse(p, o.WarehouseID); err != nil {
			return model.BulkResponse{}, err
		}
	}
	var res model.BulkResponse
	err := s.tx(ctx, func(q Queries) error {
		var whIDs, ownerIDs, itemIDs []int64
		for _, o := range orders {
			whIDs = append(whIDs, o.WarehouseID)
			ownerIDs = append(ownerIDs, o.OwnerID)
			for _, l := range o.Lines {
				itemIDs = append(itemIDs, l.ItemID)
			}
		}
		whs, err := q.ExistingWarehouses(ctx, uniqueInt64(whIDs))
		if err != nil {
			return err
		}
		owners, err := q.ExistingOwners(ctx, uniqueInt64(ownerIDs))
		if err != nil {
			return err
		}
		items, err := q.ItemsForRef(ctx, uniqueInt64(itemIDs))
		if err != nil {
			return err
		}
		whSet := toSet(whs)
		ownerSet := toSet(owners)
		refs := refResult{items: make(map[int64]ItemRef, len(items))}
		for _, it := range items {
			refs.items[it.ItemID] = it
		}
		var details []apperr.Detail
		for i, o := range orders {
			if _, ok := whSet[o.WarehouseID]; !ok {
				details = append(details, apperr.Detail{Field: fmt.Sprintf("orders[%d].warehouseId", i), Reason: "INVALID_REFERENCE"})
			}
			if _, ok := ownerSet[o.OwnerID]; !ok {
				details = append(details, apperr.Detail{Field: fmt.Sprintf("orders[%d].ownerId", i), Reason: "INVALID_REFERENCE"})
			}
			for j, l := range o.Lines {
				if !refs.itemOK(l.ItemID, o.OwnerID) {
					details = append(details, apperr.Detail{Field: fmt.Sprintf("orders[%d].lines[%d].itemId", i, j), Reason: "INVALID_REFERENCE"})
				}
			}
		}
		if len(details) > 0 {
			return apperr.InvalidReference(details)
		}

		keyOwners := make([]int64, len(orders))
		keyNos := make([]string, len(orders))
		for i, o := range orders {
			keyOwners[i], keyNos[i] = o.OwnerID, o.OrderNo
		}
		dups, err := q.ExistingOrderNos(ctx, keyOwners, keyNos)
		if err != nil {
			return err
		}
		if len(dups) > 0 {
			dupSet := make(map[OwnerOrderNo]struct{}, len(dups))
			for _, d := range dups {
				dupSet[d] = struct{}{}
			}
			for i, o := range orders {
				if _, ok := dupSet[OwnerOrderNo{OwnerID: o.OwnerID, OrderNo: o.OrderNo}]; ok {
					details = append(details, apperr.Detail{Field: fmt.Sprintf("orders[%d].orderNo", i), Reason: "DUPLICATE_VALUE"})
				}
			}
			return apperr.Duplicate(details)
		}

		res = model.BulkResponse{Orders: make([]model.BulkCreated, 0, len(orders))}
		for i, o := range orders {
			id, err := q.InsertOrder(ctx, o.OrderInsert)
			if IsUniqueViolation(err) {
				return apperr.Duplicate(apperr.One(fmt.Sprintf("orders[%d].orderNo", i), "DUPLICATE_VALUE"))
			}
			if err != nil {
				return err
			}
			if err := q.InsertOrderLines(ctx, id, o.Lines); err != nil {
				return err
			}
			res.Orders = append(res.Orders, model.BulkCreated{OutboundOrderID: id, OrderNo: o.OrderNo})
		}
		res.CreatedCount = int64(len(res.Orders))
		return nil
	})
	return res, err
}

func toSet(v []int64) map[int64]struct{} {
	m := make(map[int64]struct{}, len(v))
	for _, x := range v {
		m[x] = struct{}{}
	}
	return m
}

// loadOrder は Q16a → Q16b → Q16c でレスポンスを組み立てる。
func loadOrder(ctx context.Context, q Queries, orderID int64) (model.OutboundOrder, error) {
	head, err := q.GetOrder(ctx, orderID)
	if err != nil {
		return model.OutboundOrder{}, err
	}
	if head == nil {
		return model.OutboundOrder{}, apperr.NotFound()
	}
	return loadOrderDetail(ctx, q, head)
}

func loadOrderDetail(ctx context.Context, q Queries, head *model.OutboundOrder) (model.OutboundOrder, error) {
	order := *head
	lines, err := q.OrderLines(ctx, order.OutboundOrderID)
	if err != nil {
		return order, err
	}
	allocs, err := q.OrderAllocations(ctx, order.OutboundOrderID)
	if err != nil {
		return order, err
	}
	idx := make(map[int64]int, len(lines))
	for i := range lines {
		lines[i].Allocations = []model.Allocation{}
		idx[lines[i].OutboundOrderLineID] = i
	}
	for _, a := range allocs {
		if i, ok := idx[a.LineID]; ok {
			lines[i].Allocations = append(lines[i].Allocations, a.Allocation)
		}
	}
	if lines == nil {
		lines = []model.OutboundOrderLine{}
	}
	order.Lines = lines
	return order, nil
}

// GetOrder は A16 出荷指示詳細。orderID が nil なら存在しない ID として扱う。
func (s *Service) GetOrder(ctx context.Context, p *auth.Principal, orderID *int64) (model.OutboundOrder, error) {
	if orderID == nil {
		return model.OutboundOrder{}, apperr.NotFound()
	}
	var order model.OutboundOrder
	err := s.read(ctx, func(q Queries) error {
		head, err := q.GetOrder(ctx, *orderID)
		if err != nil {
			return err
		}
		if head == nil {
			return apperr.NotFound()
		}
		if err := checkWarehouse(p, head.WarehouseID); err != nil {
			return err
		}
		order, err = loadOrderDetail(ctx, q, head)
		return err
	})
	return order, err
}

// SearchOrders は A17 出荷指示検索。
func (s *Service) SearchOrders(ctx context.Context, p *auth.Principal, f OrderFilter, pg Paging) (model.Page[model.OutboundOrderSummary], error) {
	if err := checkWarehouse(p, f.WarehouseID); err != nil {
		return model.Page[model.OutboundOrderSummary]{}, err
	}
	var (
		total int64
		items []model.OutboundOrderSummary
	)
	err := s.read(ctx, func(q Queries) error {
		var err error
		if total, err = q.CountOrders(ctx, f); err != nil || pg.skip(total) {
			return err
		}
		items, err = q.SearchOrders(ctx, f, pg.Size, pg.offset())
		return err
	})
	return page(items, pg, total), err
}

type plannedAllocation struct {
	lineID      int64
	inventoryID int64
	qty         int64
}

// Allocate は A18 引当（FEFO・全量引当）。
func (s *Service) Allocate(ctx context.Context, p *auth.Principal, orderID *int64, now time.Time) (model.OutboundOrder, error) {
	if orderID == nil {
		return model.OutboundOrder{}, apperr.NotFound()
	}
	var order model.OutboundOrder
	err := s.tx(ctx, func(q Queries) error {
		head, err := q.LockOrderForAllocate(ctx, *orderID)
		if err != nil {
			return err
		}
		if head == nil {
			return apperr.NotFound()
		}
		if err := checkWarehouse(p, head.WarehouseID); err != nil {
			return err
		}
		if head.Status != "RECEIVED" {
			return apperr.InvalidStatus()
		}
		lines, err := q.OrderLines(ctx, *orderID)
		if err != nil {
			return err
		}
		itemIDs := make([]int64, len(lines))
		for i, l := range lines {
			itemIDs[i] = l.ItemID
		}
		cands, err := q.LockCandidates(ctx, head.WarehouseID, head.OwnerID, uniqueInt64(itemIDs), head.RequestedShipDate)
		if err != nil {
			return err
		}
		sort.SliceStable(cands, func(a, b int) bool {
			ca, cb := cands[a], cands[b]
			if c := compareDateNullsLast(ca.ExpiryDate, cb.ExpiryDate); c != 0 {
				return c < 0
			}
			if ca.LocationType != cb.LocationType {
				return ca.LocationType == "PICK"
			}
			if ca.LocationCode != cb.LocationCode {
				return ca.LocationCode < cb.LocationCode
			}
			return ca.InventoryID < cb.InventoryID
		})
		byItem := make(map[int64][]int, len(itemIDs))
		remaining := make(map[int64]int64, len(cands))
		for i, c := range cands {
			byItem[c.ItemID] = append(byItem[c.ItemID], i)
			remaining[c.InventoryID] = c.OnHandQty - c.AllocatedQty
		}

		var (
			plans   []plannedAllocation
			details []apperr.Detail
		)
		for i, l := range lines { // lines は lineNo の昇順
			need := l.OrderedQty
			for _, ci := range byItem[l.ItemID] {
				if need == 0 {
					break
				}
				invID := cands[ci].InventoryID
				take := min(need, remaining[invID])
				if take <= 0 {
					continue
				}
				remaining[invID] -= take
				need -= take
				plans = append(plans, plannedAllocation{lineID: l.OutboundOrderLineID, inventoryID: invID, qty: take})
			}
			if need > 0 {
				details = append(details, apperr.Detail{Field: fmt.Sprintf("lines[%d].orderedQty", i), Reason: "INSUFFICIENT_STOCK"})
			}
		}
		if len(details) > 0 {
			return apperr.InsufficientStock(details)
		}

		perInv := make(map[int64]int64)
		for _, pa := range plans {
			perInv[pa.inventoryID] += pa.qty
		}
		invIDs := make([]int64, 0, len(perInv))
		for id := range perInv {
			invIDs = append(invIDs, id)
		}
		sort.Slice(invIDs, func(a, b int) bool { return invIDs[a] < invIDs[b] })
		for _, id := range invIDs {
			if err := q.AddAllocated(ctx, id, perInv[id], now); err != nil {
				return err
			}
		}
		lineIDs := make([]int64, len(plans))
		allocInv := make([]int64, len(plans))
		qtys := make([]int64, len(plans))
		for i, pa := range plans {
			lineIDs[i], allocInv[i], qtys[i] = pa.lineID, pa.inventoryID, pa.qty
		}
		if err := q.InsertAllocations(ctx, lineIDs, allocInv, qtys, now); err != nil {
			return err
		}
		for _, l := range lines {
			if err := q.SetLineAllocated(ctx, l.OutboundOrderLineID); err != nil {
				return err
			}
		}
		if err := q.MarkAllocated(ctx, *orderID, now); err != nil {
			return err
		}
		order, err = loadOrder(ctx, q, *orderID)
		return err
	})
	return order, err
}

// Ship は A19 出荷確定。
func (s *Service) Ship(ctx context.Context, p *auth.Principal, orderID *int64, now time.Time) (model.OutboundOrder, error) {
	if orderID == nil {
		return model.OutboundOrder{}, apperr.NotFound()
	}
	var order model.OutboundOrder
	err := s.tx(ctx, func(q Queries) error {
		head, err := q.LockOrderForShip(ctx, *orderID)
		if err != nil {
			return err
		}
		if head == nil {
			return apperr.NotFound()
		}
		if err := checkWarehouse(p, head.WarehouseID); err != nil {
			return err
		}
		if head.Status != "ALLOCATED" {
			return apperr.InvalidStatus()
		}
		allocs, err := q.OrderAllocationsForUpdate(ctx, *orderID) // inventory_id → allocation_id の昇順
		if err != nil {
			return err
		}
		ids := make([]int64, len(allocs))
		for i, a := range allocs {
			ids[i] = a.InventoryID
		}
		invs, err := q.LockInventoriesForShip(ctx, uniqueInt64(ids))
		if err != nil {
			return err
		}
		invByID := make(map[int64]InventoryKey, len(invs))
		for _, inv := range invs {
			invByID[inv.InventoryID] = inv
		}
		for _, a := range allocs {
			if err := q.ShipInventory(ctx, a.InventoryID, a.Qty, now); err != nil {
				return err
			}
			inv := invByID[a.InventoryID]
			if err := q.InsertShipTxn(ctx, Txn{
				WarehouseID: inv.WarehouseID, OwnerID: inv.OwnerID, ItemID: inv.ItemID, LocationID: inv.LocationID,
				InventoryID: inv.InventoryID, LotNo: inv.LotNo, ExpiryDate: inv.ExpiryDate, Qty: -a.Qty,
				RefID: orderID, UserID: p.UserID, OccurredAt: now,
			}); err != nil {
				return err
			}
		}
		if err := q.SetShippedQty(ctx, *orderID); err != nil {
			return err
		}
		if err := q.MarkShipped(ctx, *orderID, now); err != nil {
			return err
		}
		order, err = loadOrder(ctx, q, *orderID)
		return err
	})
	return order, err
}

// Cancel は A20 出荷指示取消。
func (s *Service) Cancel(ctx context.Context, p *auth.Principal, orderID *int64, now time.Time) (model.OutboundOrder, error) {
	if orderID == nil {
		return model.OutboundOrder{}, apperr.NotFound()
	}
	var order model.OutboundOrder
	err := s.tx(ctx, func(q Queries) error {
		head, err := q.LockOrderForCancel(ctx, *orderID)
		if err != nil {
			return err
		}
		if head == nil {
			return apperr.NotFound()
		}
		if err := checkWarehouse(p, head.WarehouseID); err != nil {
			return err
		}
		if head.Status != "RECEIVED" && head.Status != "ALLOCATED" {
			return apperr.InvalidStatus()
		}
		if head.Status == "ALLOCATED" {
			allocs, err := q.OrderAllocationsForUpdate(ctx, *orderID)
			if err != nil {
				return err
			}
			ids := make([]int64, len(allocs))
			for i, a := range allocs {
				ids[i] = a.InventoryID
			}
			if err := q.LockInventoryIDs(ctx, uniqueInt64(ids)); err != nil {
				return err
			}
			for _, a := range allocs {
				if err := q.SubAllocated(ctx, a.InventoryID, a.Qty, now); err != nil {
					return err
				}
			}
			if err := q.DeleteAllocations(ctx, *orderID); err != nil {
				return err
			}
			if err := q.ResetLineAllocated(ctx, *orderID); err != nil {
				return err
			}
		}
		if err := q.MarkCancelled(ctx, *orderID, now); err != nil {
			return err
		}
		order, err = loadOrder(ctx, q, *orderID)
		return err
	})
	return order, err
}
