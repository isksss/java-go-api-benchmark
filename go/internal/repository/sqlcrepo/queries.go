package sqlcrepo

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/isksss/java-go-api-benchmark/go/internal/jsonx"
	"github.com/isksss/java-go-api-benchmark/go/internal/model"
	"github.com/isksss/java-go-api-benchmark/go/internal/repository/sqlcrepo/db"
	"github.com/isksss/java-go-api-benchmark/go/internal/service"
)

func noRows(err error) bool { return errors.Is(err, pgx.ErrNoRows) }

// exists は SELECT 1 の結果を真偽値にする。
func exists(_ int32, err error) (bool, error) {
	if noRows(err) {
		return false, nil
	}
	return err == nil, err
}

// ---------------------------------------------------------------
// 参照系
// ---------------------------------------------------------------

func (r *queries) FindUser(ctx context.Context, loginID string) (*service.UserAuth, error) {
	u, err := r.q.Q01aFindUser(ctx, loginID)
	if noRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &service.UserAuth{UserID: u.UserID, PasswordHash: u.PasswordHash, Role: u.Role, IsActive: u.IsActive}, nil
}

func (r *queries) UserWarehouses(ctx context.Context, userID int64) ([]int64, error) {
	return r.q.Q01bUserWarehouses(ctx, userID)
}

func (r *queries) Ping(ctx context.Context) error {
	_, err := r.q.Q02Ping(ctx)
	return err
}

func (r *queries) GetItem(ctx context.Context, itemID int64) (*model.Item, error) {
	it, err := r.q.Q04GetItem(ctx, itemID)
	if noRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	m := toItem(it)
	return &m, nil
}

func (r *queries) ItemExists(ctx context.Context, itemID int64) (bool, error) {
	return exists(r.q.Q10aItemExists(ctx, itemID))
}

func (r *queries) CountSummary(ctx context.Context, warehouseID, ownerID int64) (int64, error) {
	return r.q.Q09aCountSummary(ctx, db.Q09aCountSummaryParams{WarehouseID: warehouseID, OwnerID: ownerID})
}

func (r *queries) SearchSummary(ctx context.Context, warehouseID, ownerID, limit, offset int64) ([]model.InventorySummary, error) {
	rows, err := r.q.Q09bSearchSummary(ctx, db.Q09bSearchSummaryParams{WarehouseID: warehouseID, OwnerID: ownerID, Limit: limit, Offset: offset})
	if err != nil {
		return nil, err
	}
	out := make([]model.InventorySummary, len(rows))
	for i, x := range rows {
		out[i] = model.InventorySummary{
			ItemID: x.ItemID, SkuCode: x.SkuCode, ItemName: x.ItemName, OnHandQty: x.OnHandQty,
			AllocatedQty: x.AllocatedQty, AvailableQty: x.AvailableQty, HoldQty: x.HoldQty, DamagedQty: x.DamagedQty,
			LocationCount: x.LocationCount, NearestExpiryDate: fromDate(x.NearestExpiryDate),
		}
	}
	return out, nil
}

func (r *queries) CountTransactions(ctx context.Context, f service.TxnFilter) (int64, error) {
	return r.q.Q10bCountTransactions(ctx, db.Q10bCountTransactionsParams{
		ItemID: f.ItemID, WarehouseID: f.WarehouseID, OccurredAt: ts(f.From), OccurredAt_2: ts(f.To),
	})
}

func (r *queries) SearchTransactions(ctx context.Context, f service.TxnFilter, limit, offset int64) ([]model.Transaction, error) {
	rows, err := r.q.Q10cSearchTransactions(ctx, db.Q10cSearchTransactionsParams{
		ItemID: f.ItemID, WarehouseID: f.WarehouseID, OccurredAt: ts(f.From), OccurredAt_2: ts(f.To), Limit: limit, Offset: offset,
	})
	if err != nil {
		return nil, err
	}
	out := make([]model.Transaction, len(rows))
	for i, x := range rows {
		out[i] = model.Transaction{
			TxnID: x.TxnID, TxnType: x.TxnType, Qty: int64(x.Qty), LocationCode: x.LocationCode,
			LotNo: model.LotNo(x.LotNo), ExpiryDate: fromDate(x.ExpiryDate), RefType: fromText(x.RefType),
			RefID: fromInt8(x.RefID), UserID: x.UserID, OccurredAt: jsonx.Timestamp(x.OccurredAt),
		}
	}
	return out, nil
}

func (r *queries) GetOrder(ctx context.Context, orderID int64) (*model.OutboundOrder, error) {
	x, err := r.q.Q16aGetOrder(ctx, orderID)
	if noRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &model.OutboundOrder{
		OutboundOrderID: x.OutboundOrderID, WarehouseID: x.WarehouseID, OwnerID: x.OwnerID, OrderNo: x.OrderNo,
		RequestedShipDate: jsonx.Date(x.RequestedShipDate.Time), Priority: int64(x.Priority),
		ShipTo: model.ShipTo{
			Name: x.ShipToName, PostalCode: x.ShipToPostalCode, Prefecture: x.ShipToPrefecture,
			Address: x.ShipToAddress, Phone: x.ShipToPhone,
		},
		Status: x.Status, Version: int64(x.Version),
		AllocatedAt: jsonx.TimestampPtr(x.AllocatedAt.Time, x.AllocatedAt.Valid),
		ShippedAt:   jsonx.TimestampPtr(x.ShippedAt.Time, x.ShippedAt.Valid),
		CancelledAt: jsonx.TimestampPtr(x.CancelledAt.Time, x.CancelledAt.Valid),
		CreatedAt:   jsonx.Timestamp(x.CreatedAt), UpdatedAt: jsonx.Timestamp(x.UpdatedAt),
	}, nil
}

func (r *queries) OrderLines(ctx context.Context, orderID int64) ([]model.OutboundOrderLine, error) {
	rows, err := r.q.Q16bOrderLines(ctx, orderID)
	if err != nil {
		return nil, err
	}
	out := make([]model.OutboundOrderLine, len(rows))
	for i, x := range rows {
		out[i] = model.OutboundOrderLine{
			OutboundOrderLineID: x.OutboundOrderLineID, LineNo: int64(x.LineNo), ItemID: x.ItemID,
			SkuCode: x.SkuCode, ItemName: x.ItemName, OrderedQty: int64(x.OrderedQty),
			AllocatedQty: int64(x.AllocatedQty), ShippedQty: int64(x.ShippedQty),
		}
	}
	return out, nil
}

func (r *queries) OrderAllocations(ctx context.Context, orderID int64) ([]service.AllocationView, error) {
	rows, err := r.q.Q16cOrderAllocations(ctx, orderID)
	if err != nil {
		return nil, err
	}
	out := make([]service.AllocationView, len(rows))
	for i, x := range rows {
		out[i] = service.AllocationView{LineID: x.OutboundOrderLineID, Allocation: model.Allocation{
			AllocationID: x.AllocationID, InventoryID: x.InventoryID, LocationCode: x.LocationCode,
			LotNo: model.LotNo(x.LotNo), ExpiryDate: fromDate(x.ExpiryDate), Qty: int64(x.Qty),
		}}
	}
	return out, nil
}

// ---------------------------------------------------------------
// 商品
// ---------------------------------------------------------------

func (r *queries) OwnerExists(ctx context.Context, ownerID int64) (bool, error) {
	return exists(r.q.Q06aOwnerExists(ctx, ownerID))
}

func (r *queries) InsertItem(ctx context.Context, in service.ItemInsert) (model.Item, error) {
	price, err := numeric(in.UnitPrice)
	if err != nil {
		return model.Item{}, err
	}
	it, err := r.q.Q06bInsertItem(ctx, db.Q06bInsertItemParams{
		OwnerID: in.OwnerID, SkuCode: in.SkuCode, ItemName: in.ItemName, JanCode: text(in.JanCode),
		CategoryCode: in.CategoryCode, UnitPrice: price, WeightG: int32(in.WeightG),
		LotManaged: in.LotManaged, ExpiryManaged: in.ExpiryManaged, CreatedAt: ts(in.Now),
	})
	if err != nil {
		return model.Item{}, err
	}
	return toItem(it), nil
}

func (r *queries) UpdateItem(ctx context.Context, in service.ItemUpdate) (*model.Item, error) {
	price, err := numeric(in.UnitPrice)
	if err != nil {
		return nil, err
	}
	it, err := r.q.Q07aUpdateItem(ctx, db.Q07aUpdateItemParams{
		ItemID: in.ItemID, ItemName: in.ItemName, JanCode: text(in.JanCode), CategoryCode: in.CategoryCode,
		UnitPrice: price, WeightG: int32(in.WeightG), Status: in.Status, Version: int32(in.Version), UpdatedAt: ts(in.Now),
	})
	if noRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	m := toItem(it)
	return &m, nil
}

// ---------------------------------------------------------------
// 参照チェック
// ---------------------------------------------------------------

func (r *queries) WarehouseExists(ctx context.Context, warehouseID int64) (bool, error) {
	return exists(r.q.R01WarehouseExists(ctx, warehouseID))
}

func (r *queries) ItemsForRef(ctx context.Context, itemIDs []int64) ([]service.ItemRef, error) {
	rows, err := r.q.R03ItemsForRef(ctx, itemIDs)
	if err != nil {
		return nil, err
	}
	out := make([]service.ItemRef, len(rows))
	for i, x := range rows {
		out[i] = service.ItemRef{ItemID: x.ItemID, OwnerID: x.OwnerID, LotManaged: x.LotManaged, ExpiryManaged: x.ExpiryManaged, Status: x.Status}
	}
	return out, nil
}

// ---------------------------------------------------------------
// 入荷
// ---------------------------------------------------------------

func (r *queries) InsertInboundPlan(ctx context.Context, in service.InboundPlanInsert) (int64, error) {
	return r.q.Q11aInsertInboundPlan(ctx, db.Q11aInsertInboundPlanParams{
		WarehouseID: in.WarehouseID, OwnerID: in.OwnerID, PlanNo: in.PlanNo, SupplierName: in.SupplierName,
		PlannedDate: date(in.PlannedDate), CreatedBy: in.CreatedBy, CreatedAt: ts(in.Now),
	})
}

func (r *queries) InsertInboundPlanLines(ctx context.Context, planID int64, lines []service.InboundLineInsert) error {
	p := db.Q11bInsertInboundPlanLinesParams{
		InboundPlanID: planID,
		Column2:       make([]int32, len(lines)),
		Column3:       make([]int64, len(lines)),
		Column4:       make([]string, len(lines)),
		Column5:       make([]pgtype.Date, len(lines)),
		Column6:       make([]int32, len(lines)),
	}
	for i, l := range lines {
		p.Column2[i], p.Column3[i], p.Column4[i] = int32(l.LineNo), l.ItemID, l.LotNo
		p.Column5[i], p.Column6[i] = dateP(l.ExpiryDate), int32(l.PlannedQty)
	}
	return r.q.Q11bInsertInboundPlanLines(ctx, p)
}

func (r *queries) GetInboundPlan(ctx context.Context, planID int64) (model.InboundPlan, error) {
	x, err := r.q.Q11cGetInboundPlan(ctx, planID)
	if err != nil {
		return model.InboundPlan{}, err
	}
	return model.InboundPlan{
		InboundPlanID: x.InboundPlanID, WarehouseID: x.WarehouseID, OwnerID: x.OwnerID, PlanNo: x.PlanNo,
		SupplierName: x.SupplierName, PlannedDate: jsonx.Date(x.PlannedDate.Time), Status: x.Status,
		Version: int64(x.Version), CreatedAt: jsonx.Timestamp(x.CreatedAt), UpdatedAt: jsonx.Timestamp(x.UpdatedAt),
	}, nil
}

func (r *queries) InboundPlanLines(ctx context.Context, planID int64) ([]model.InboundPlanLine, error) {
	rows, err := r.q.Q11dInboundPlanLines(ctx, planID)
	if err != nil {
		return nil, err
	}
	out := make([]model.InboundPlanLine, len(rows))
	for i, x := range rows {
		out[i] = model.InboundPlanLine{
			InboundPlanLineID: x.InboundPlanLineID, LineNo: int64(x.LineNo), ItemID: x.ItemID, SkuCode: x.SkuCode,
			LotNo: model.LotNo(x.LotNo), ExpiryDate: fromDate(x.ExpiryDate),
			PlannedQty: int64(x.PlannedQty), ReceivedQty: int64(x.ReceivedQty),
		}
	}
	return out, nil
}

func (r *queries) LockInboundPlan(ctx context.Context, planID int64) (*service.PlanLock, error) {
	x, err := r.q.Q12aLockInboundPlan(ctx, planID)
	if noRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &service.PlanLock{InboundPlanID: x.InboundPlanID, WarehouseID: x.WarehouseID, OwnerID: x.OwnerID, Status: x.Status}, nil
}

func (r *queries) InboundPlanLinesRaw(ctx context.Context, planID int64) ([]service.PlanLine, error) {
	rows, err := r.q.Q12bInboundPlanLinesRaw(ctx, planID)
	if err != nil {
		return nil, err
	}
	out := make([]service.PlanLine, len(rows))
	for i, x := range rows {
		out[i] = service.PlanLine{
			InboundPlanLineID: x.InboundPlanLineID, LineNo: int64(x.LineNo), ItemID: x.ItemID, LotNo: x.LotNo,
			ExpiryDate: fromDate(x.ExpiryDate), PlannedQty: int64(x.PlannedQty), ReceivedQty: int64(x.ReceivedQty),
		}
	}
	return out, nil
}

func (r *queries) LocationsByCodes(ctx context.Context, warehouseID int64, codes []string) ([]service.LocationRow, error) {
	rows, err := r.q.Q12cLocationsByCodes(ctx, db.Q12cLocationsByCodesParams{WarehouseID: warehouseID, Column2: codes})
	if err != nil {
		return nil, err
	}
	out := make([]service.LocationRow, len(rows))
	for i, x := range rows {
		out[i] = service.LocationRow{LocationID: x.LocationID, LocationCode: x.LocationCode, IsActive: x.IsActive}
	}
	return out, nil
}

func (r *queries) ReceiveInventory(ctx context.Context, in service.InventoryReceive) (int64, error) {
	return r.q.Q12dUpsertInventory(ctx, db.Q12dUpsertInventoryParams{
		WarehouseID: in.WarehouseID, LocationID: in.LocationID, OwnerID: in.OwnerID, ItemID: in.ItemID,
		LotNo: in.LotNo, ExpiryDate: dateP(in.ExpiryDate), OnHandQty: int32(in.Qty), CreatedAt: ts(in.Now),
	})
}

func (r *queries) InsertReceiveTxn(ctx context.Context, t service.Txn) error {
	return r.q.Q12eInsertReceiveTxn(ctx, db.Q12eInsertReceiveTxnParams{
		WarehouseID: t.WarehouseID, OwnerID: t.OwnerID, ItemID: t.ItemID, LocationID: t.LocationID,
		InventoryID: t.InventoryID, LotNo: t.LotNo, ExpiryDate: dateP(t.ExpiryDate), Qty: int32(t.Qty),
		RefID: int8p(t.RefID), UserID: t.UserID, OccurredAt: ts(t.OccurredAt),
	})
}

func (r *queries) AddReceivedQty(ctx context.Context, lineID int64, qty int64) error {
	return r.q.Q12fAddReceivedQty(ctx, db.Q12fAddReceivedQtyParams{InboundPlanLineID: lineID, ReceivedQty: int32(qty)})
}

func (r *queries) UpdateInboundPlanStatus(ctx context.Context, planID int64, status string, now time.Time) error {
	return r.q.Q12gUpdateInboundPlanStatus(ctx, db.Q12gUpdateInboundPlanStatusParams{InboundPlanID: planID, Status: status, UpdatedAt: ts(now)})
}

// ---------------------------------------------------------------
// 移動
// ---------------------------------------------------------------

func (r *queries) GetInventory(ctx context.Context, inventoryID int64) (*service.InventoryKey, error) {
	x, err := r.q.Q13aGetInventory(ctx, inventoryID)
	if noRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &service.InventoryKey{
		InventoryID: x.InventoryID, WarehouseID: x.WarehouseID, LocationID: x.LocationID, OwnerID: x.OwnerID,
		ItemID: x.ItemID, LotNo: x.LotNo, ExpiryDate: fromDate(x.ExpiryDate), Status: x.Status,
	}, nil
}

func (r *queries) FindLocation(ctx context.Context, warehouseID int64, code string) (*service.LocationRow, error) {
	x, err := r.q.Q13bFindLocation(ctx, db.Q13bFindLocationParams{WarehouseID: warehouseID, LocationCode: code})
	if noRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &service.LocationRow{LocationID: x.LocationID, LocationCode: code, IsActive: x.IsActive}, nil
}

func (r *queries) CreateInventoryIfAbsent(ctx context.Context, k service.InventoryKey, now time.Time) (int64, bool, error) {
	id, err := r.q.Q13cCreateInventoryIfAbsent(ctx, db.Q13cCreateInventoryIfAbsentParams{
		WarehouseID: k.WarehouseID, LocationID: k.LocationID, OwnerID: k.OwnerID, ItemID: k.ItemID,
		LotNo: k.LotNo, ExpiryDate: dateP(k.ExpiryDate), Status: k.Status, CreatedAt: ts(now),
	})
	if noRows(err) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return id, true, nil
}

func (r *queries) FindInventoryByKey(ctx context.Context, k service.InventoryKey) (int64, error) {
	return r.q.Q13dFindInventoryByKey(ctx, db.Q13dFindInventoryByKeyParams{
		LocationID: k.LocationID, OwnerID: k.OwnerID, ItemID: k.ItemID, LotNo: k.LotNo,
		ExpiryDate: dateP(k.ExpiryDate), Status: k.Status,
	})
}

func (r *queries) LockInventoryPair(ctx context.Context, id1, id2 int64) ([]service.InventoryQty, error) {
	rows, err := r.q.Q13eLockInventoryPair(ctx, db.Q13eLockInventoryPairParams{InventoryID: id1, InventoryID_2: id2})
	if err != nil {
		return nil, err
	}
	out := make([]service.InventoryQty, len(rows))
	for i, x := range rows {
		out[i] = service.InventoryQty{InventoryID: x.InventoryID, OnHandQty: int64(x.OnHandQty), AllocatedQty: int64(x.AllocatedQty)}
	}
	return out, nil
}

func (r *queries) AddOnHand(ctx context.Context, inventoryID int64, delta int64, now time.Time) error {
	return r.q.Q13fAddOnHand(ctx, db.Q13fAddOnHandParams{InventoryID: inventoryID, OnHandQty: int32(delta), UpdatedAt: ts(now)})
}

func (r *queries) InsertMoveTxns(ctx context.Context, out service.Txn, in service.Txn) error {
	return r.q.Q13gInsertMoveTxns(ctx, db.Q13gInsertMoveTxnsParams{
		WarehouseID: out.WarehouseID, OwnerID: out.OwnerID, ItemID: out.ItemID, LocationID: out.LocationID,
		InventoryID: out.InventoryID, LotNo: out.LotNo, ExpiryDate: dateP(out.ExpiryDate), Qty: int32(out.Qty),
		UserID: out.UserID, OccurredAt: ts(out.OccurredAt),
		LocationID_2: in.LocationID, InventoryID_2: in.InventoryID, Qty_2: int32(in.Qty),
	})
}

func (r *queries) InventoryPairView(ctx context.Context, id1, id2 int64) ([]model.Inventory, error) {
	rows, err := r.q.Q13hInventoryPairView(ctx, db.Q13hInventoryPairViewParams{InventoryID: id1, InventoryID_2: id2})
	if err != nil {
		return nil, err
	}
	out := make([]model.Inventory, len(rows))
	for i, x := range rows {
		out[i] = inventoryView(x.InventoryID, x.WarehouseID, x.LocationID, x.LocationCode, x.OwnerID, x.ItemID,
			x.SkuCode, x.ItemName, x.LotNo, x.ExpiryDate, x.Status, x.OnHandQty, x.AllocatedQty, x.UpdatedAt)
	}
	return out, nil
}

func inventoryView(id, wh, locID int64, locCode string, owner, item int64, sku, name, lot string,
	exp pgtype.Date, status string, onHand, alloc int32, updated time.Time) model.Inventory {
	return model.Inventory{
		InventoryID: id, WarehouseID: wh, LocationID: locID, LocationCode: locCode, OwnerID: owner, ItemID: item,
		SkuCode: sku, ItemName: name, LotNo: model.LotNo(lot), ExpiryDate: fromDate(exp), Status: status,
		OnHandQty: int64(onHand), AllocatedQty: int64(alloc), AvailableQty: int64(onHand) - int64(alloc),
		UpdatedAt: jsonx.Timestamp(updated),
	}
}

// ---------------------------------------------------------------
// 出荷
// ---------------------------------------------------------------

func (r *queries) InsertOrder(ctx context.Context, in service.OrderInsert) (int64, error) {
	return r.q.Q14aInsertOrder(ctx, db.Q14aInsertOrderParams{
		WarehouseID: in.WarehouseID, OwnerID: in.OwnerID, OrderNo: in.OrderNo, RequestedShipDate: date(in.RequestedShipDate),
		Priority: int16(in.Priority), ShipToName: in.ShipTo.Name, ShipToPostalCode: in.ShipTo.PostalCode,
		ShipToPrefecture: in.ShipTo.Prefecture, ShipToAddress: in.ShipTo.Address, ShipToPhone: in.ShipTo.Phone,
		CreatedBy: in.CreatedBy, CreatedAt: ts(in.Now),
	})
}

func (r *queries) InsertOrderLines(ctx context.Context, orderID int64, lines []service.OrderLineInsert) error {
	p := db.Q14bInsertOrderLinesParams{
		OutboundOrderID: orderID,
		Column2:         make([]int32, len(lines)),
		Column3:         make([]int64, len(lines)),
		Column4:         make([]int32, len(lines)),
	}
	for i, l := range lines {
		p.Column2[i], p.Column3[i], p.Column4[i] = int32(l.LineNo), l.ItemID, int32(l.OrderedQty)
	}
	return r.q.Q14bInsertOrderLines(ctx, p)
}

func (r *queries) ExistingWarehouses(ctx context.Context, ids []int64) ([]int64, error) {
	return r.q.Q15aExistingWarehouses(ctx, ids)
}

func (r *queries) ExistingOwners(ctx context.Context, ids []int64) ([]int64, error) {
	return r.q.Q15bExistingOwners(ctx, ids)
}

func (r *queries) ExistingOrderNos(ctx context.Context, ownerIDs []int64, orderNos []string) ([]service.OwnerOrderNo, error) {
	rows, err := r.q.Q15cExistingOrderNos(ctx, db.Q15cExistingOrderNosParams{Column1: ownerIDs, Column2: orderNos})
	if err != nil {
		return nil, err
	}
	out := make([]service.OwnerOrderNo, len(rows))
	for i, x := range rows {
		out[i] = service.OwnerOrderNo{OwnerID: x.OwnerID, OrderNo: x.OrderNo}
	}
	return out, nil
}

func (r *queries) LockOrderForAllocate(ctx context.Context, orderID int64) (*service.OrderLock, error) {
	x, err := r.q.Q18aLockOrder(ctx, orderID)
	if noRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &service.OrderLock{
		OutboundOrderID: x.OutboundOrderID, WarehouseID: x.WarehouseID, OwnerID: x.OwnerID,
		RequestedShipDate: jsonx.Date(x.RequestedShipDate.Time), Status: x.Status,
	}, nil
}

func (r *queries) LockCandidates(ctx context.Context, warehouseID, ownerID int64, itemIDs []int64, shipDate jsonx.Date) ([]service.Candidate, error) {
	rows, err := r.q.Q18bLockCandidates(ctx, db.Q18bLockCandidatesParams{
		WarehouseID: warehouseID, OwnerID: ownerID, Column3: itemIDs, ExpiryDate: date(shipDate),
	})
	if err != nil {
		return nil, err
	}
	out := make([]service.Candidate, len(rows))
	for i, x := range rows {
		out[i] = service.Candidate{
			InventoryID: x.InventoryID, ItemID: x.ItemID, ExpiryDate: fromDate(x.ExpiryDate), LocationType: x.LocationType,
			LocationCode: x.LocationCode, OnHandQty: int64(x.OnHandQty), AllocatedQty: int64(x.AllocatedQty),
		}
	}
	return out, nil
}

func (r *queries) AddAllocated(ctx context.Context, inventoryID int64, qty int64, now time.Time) error {
	return r.q.Q18cAddAllocated(ctx, db.Q18cAddAllocatedParams{InventoryID: inventoryID, AllocatedQty: int32(qty), UpdatedAt: ts(now)})
}

func (r *queries) InsertAllocations(ctx context.Context, lineIDs, inventoryIDs []int64, qtys []int64, now time.Time) error {
	return r.q.Q18dInsertAllocations(ctx, db.Q18dInsertAllocationsParams{
		Column1: lineIDs, Column2: inventoryIDs, Column3: toInt32s(qtys), CreatedAt: ts(now),
	})
}

func (r *queries) SetLineAllocated(ctx context.Context, lineID int64) error {
	return r.q.Q18eSetLineAllocated(ctx, lineID)
}

func (r *queries) MarkAllocated(ctx context.Context, orderID int64, now time.Time) error {
	return r.q.Q18fMarkAllocated(ctx, db.Q18fMarkAllocatedParams{OutboundOrderID: orderID, AllocatedAt: ts(now)})
}

func (r *queries) LockOrderForShip(ctx context.Context, orderID int64) (*service.OrderLock, error) {
	x, err := r.q.Q19aLockOrder(ctx, orderID)
	if noRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &service.OrderLock{OutboundOrderID: x.OutboundOrderID, WarehouseID: x.WarehouseID, OwnerID: x.OwnerID, Status: x.Status}, nil
}

func (r *queries) OrderAllocationsForUpdate(ctx context.Context, orderID int64) ([]service.AllocationRow, error) {
	rows, err := r.q.Q19bAllocations(ctx, orderID)
	if err != nil {
		return nil, err
	}
	out := make([]service.AllocationRow, len(rows))
	for i, x := range rows {
		out[i] = service.AllocationRow{AllocationID: x.AllocationID, InventoryID: x.InventoryID, Qty: int64(x.Qty)}
	}
	return out, nil
}

func (r *queries) LockInventoriesForShip(ctx context.Context, ids []int64) ([]service.InventoryKey, error) {
	rows, err := r.q.Q19cLockInventories(ctx, ids)
	if err != nil {
		return nil, err
	}
	out := make([]service.InventoryKey, len(rows))
	for i, x := range rows {
		out[i] = service.InventoryKey{
			InventoryID: x.InventoryID, WarehouseID: x.WarehouseID, OwnerID: x.OwnerID, ItemID: x.ItemID,
			LocationID: x.LocationID, LotNo: x.LotNo, ExpiryDate: fromDate(x.ExpiryDate),
		}
	}
	return out, nil
}

func (r *queries) ShipInventory(ctx context.Context, inventoryID int64, qty int64, now time.Time) error {
	return r.q.Q19dShipInventory(ctx, db.Q19dShipInventoryParams{InventoryID: inventoryID, OnHandQty: int32(qty), UpdatedAt: ts(now)})
}

func (r *queries) InsertShipTxn(ctx context.Context, t service.Txn) error {
	return r.q.Q19eInsertShipTxn(ctx, db.Q19eInsertShipTxnParams{
		WarehouseID: t.WarehouseID, OwnerID: t.OwnerID, ItemID: t.ItemID, LocationID: t.LocationID,
		InventoryID: t.InventoryID, LotNo: t.LotNo, ExpiryDate: dateP(t.ExpiryDate), Qty: int32(t.Qty),
		RefID: int8p(t.RefID), UserID: t.UserID, OccurredAt: ts(t.OccurredAt),
	})
}

func (r *queries) SetShippedQty(ctx context.Context, orderID int64) error {
	return r.q.Q19fSetShippedQty(ctx, orderID)
}

func (r *queries) MarkShipped(ctx context.Context, orderID int64, now time.Time) error {
	return r.q.Q19gMarkShipped(ctx, db.Q19gMarkShippedParams{OutboundOrderID: orderID, ShippedAt: ts(now)})
}

func (r *queries) LockOrderForCancel(ctx context.Context, orderID int64) (*service.OrderLock, error) {
	x, err := r.q.Q20aLockOrder(ctx, orderID)
	if noRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &service.OrderLock{OutboundOrderID: x.OutboundOrderID, WarehouseID: x.WarehouseID, Status: x.Status}, nil
}

func (r *queries) LockInventoryIDs(ctx context.Context, ids []int64) error {
	_, err := r.q.Q20bLockInventories(ctx, ids)
	return err
}

func (r *queries) SubAllocated(ctx context.Context, inventoryID int64, qty int64, now time.Time) error {
	return r.q.Q20cSubAllocated(ctx, db.Q20cSubAllocatedParams{InventoryID: inventoryID, AllocatedQty: int32(qty), UpdatedAt: ts(now)})
}

func (r *queries) DeleteAllocations(ctx context.Context, orderID int64) error {
	return r.q.Q20dDeleteAllocations(ctx, orderID)
}

func (r *queries) ResetLineAllocated(ctx context.Context, orderID int64) error {
	return r.q.Q20eResetLineAllocated(ctx, orderID)
}

func (r *queries) MarkCancelled(ctx context.Context, orderID int64, now time.Time) error {
	return r.q.Q20fMarkCancelled(ctx, db.Q20fMarkCancelledParams{OutboundOrderID: orderID, CancelledAt: ts(now)})
}
