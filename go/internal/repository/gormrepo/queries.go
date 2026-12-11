package gormrepo

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/isksss/java-go-api-benchmark/go/internal/jsonx"
	"github.com/isksss/java-go-api-benchmark/go/internal/model"
	"github.com/isksss/java-go-api-benchmark/go/internal/service"
)

// GORM で普通に書いた問い合わせ。SQL は GORM が組み立てる（docs/05 と同じとは限らない）。
// 例外は集計の A09・A17 で、docs/06 に従い docs/05 と同じ文を Raw で発行する。

var forUpdate = clause.Locking{Strength: clause.LockingStrengthUpdate}

func notFound(err error) bool { return errors.Is(err, gorm.ErrRecordNotFound) }

func dateP(t *time.Time) *jsonx.Date {
	if t == nil {
		return nil
	}
	return jsonx.DatePtr(*t, true)
}

func timeP(d *jsonx.Date) *time.Time {
	if d == nil {
		return nil
	}
	t := d.Time()
	return &t
}

func tsP(t *time.Time) *jsonx.Timestamp {
	if t == nil {
		return nil
	}
	return jsonx.TimestampPtr(*t, true)
}

// exists は主キーで1行を探す。
func exists(db *gorm.DB, dest any, id int64) (bool, error) {
	res := db.Limit(1).Find(dest, id)
	return res.RowsAffected > 0, res.Error
}

// ---------------------------------------------------------------
// 参照系
// ---------------------------------------------------------------

func (r *queries) FindUser(ctx context.Context, loginID string) (*service.UserAuth, error) {
	var u User
	if err := r.db.Where("login_id = ?", loginID).Take(&u).Error; err != nil {
		if notFound(err) {
			return nil, nil
		}
		return nil, err
	}
	return &service.UserAuth{UserID: u.UserID, PasswordHash: u.PasswordHash, Role: u.Role, IsActive: u.IsActive}, nil
}

func (r *queries) UserWarehouses(ctx context.Context, userID int64) ([]int64, error) {
	var ids []int64
	err := r.db.Model(&UserWarehouse{}).Where("user_id = ?", userID).Order("warehouse_id").Pluck("warehouse_id", &ids).Error
	return ids, err
}

func (r *queries) Ping(ctx context.Context) error {
	return r.db.Exec("SELECT 1").Error
}

func toItem(it Item) model.Item {
	return model.Item{
		ItemID: it.ItemID, OwnerID: it.OwnerID, SkuCode: it.SkuCode, ItemName: it.ItemName, JanCode: it.JanCode,
		CategoryCode: it.CategoryCode, UnitPrice: jsonx.NormalizeDecimal2(it.UnitPrice), WeightG: int64(it.WeightG),
		LotManaged: it.LotManaged, ExpiryManaged: it.ExpiryManaged, Status: it.Status, Version: int64(it.Version),
		CreatedAt: jsonx.Timestamp(it.CreatedAt), UpdatedAt: jsonx.Timestamp(it.UpdatedAt),
	}
}

func (r *queries) GetItem(ctx context.Context, itemID int64) (*model.Item, error) {
	var it Item
	if err := r.db.Take(&it, itemID).Error; err != nil {
		if notFound(err) {
			return nil, nil
		}
		return nil, err
	}
	m := toItem(it)
	return &m, nil
}

func itemFilter(f service.ItemFilter) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		db = db.Where("owner_id = ?", f.OwnerID)
		if f.Keyword != nil {
			db = db.Where("(sku_code LIKE ? OR item_name LIKE ?)", *f.Keyword+"%", "%"+*f.Keyword+"%")
		}
		if f.Status != nil {
			db = db.Where("status = ?", *f.Status)
		}
		return db
	}
}

func (r *queries) CountItems(ctx context.Context, f service.ItemFilter) (int64, error) {
	var n int64
	err := r.db.Model(&Item{}).Scopes(itemFilter(f)).Count(&n).Error
	return n, err
}

func (r *queries) SearchItems(ctx context.Context, f service.ItemFilter, limit, offset int64) ([]model.Item, error) {
	var items []Item
	if err := r.db.Scopes(itemFilter(f)).Order("sku_code").Limit(int(limit)).Offset(int(offset)).Find(&items).Error; err != nil {
		return nil, err
	}
	out := make([]model.Item, len(items))
	for i, it := range items {
		out[i] = toItem(it)
	}
	return out, nil
}

func inventoryFilter(f service.InventoryFilter) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		db = db.Where("inventories.warehouse_id = ?", f.WarehouseID)
		if f.OwnerID != nil {
			db = db.Where("inventories.owner_id = ?", *f.OwnerID)
		}
		if f.ItemID != nil {
			db = db.Where("inventories.item_id = ?", *f.ItemID)
		}
		if f.LocationCode != nil {
			db = db.Where(`"Location".location_code LIKE ?`, *f.LocationCode+"%")
		}
		if f.LotNo != nil {
			db = db.Where("inventories.lot_no = ?", *f.LotNo)
		}
		if f.Status != nil {
			db = db.Where("inventories.status = ?", *f.Status)
		}
		if f.ExpiryBefore != nil {
			db = db.Where("inventories.expiry_date < ?", f.ExpiryBefore.Time())
		}
		if !f.IncludeZero {
			db = db.Where("inventories.on_hand_qty > 0")
		}
		return db
	}
}

func toInventory(x Inventory) model.Inventory {
	return model.Inventory{
		InventoryID: x.InventoryID, WarehouseID: x.WarehouseID, LocationID: x.LocationID, LocationCode: x.Location.LocationCode,
		OwnerID: x.OwnerID, ItemID: x.ItemID, SkuCode: x.Item.SkuCode, ItemName: x.Item.ItemName,
		LotNo: model.LotNo(x.LotNo), ExpiryDate: dateP(x.ExpiryDate), Status: x.Status,
		OnHandQty: int64(x.OnHandQty), AllocatedQty: int64(x.AllocatedQty), AvailableQty: int64(x.OnHandQty - x.AllocatedQty),
		UpdatedAt: jsonx.Timestamp(x.UpdatedAt),
	}
}

func (r *queries) CountInventories(ctx context.Context, f service.InventoryFilter) (int64, error) {
	var n int64
	err := r.db.Model(&Inventory{}).InnerJoins("Location").Scopes(inventoryFilter(f)).Count(&n).Error
	return n, err
}

func (r *queries) SearchInventories(ctx context.Context, f service.InventoryFilter, limit, offset int64) ([]model.Inventory, error) {
	var rows []Inventory
	err := r.db.InnerJoins("Location").InnerJoins("Item").Scopes(inventoryFilter(f)).
		Order(`"Location".location_code, inventories.inventory_id`).Limit(int(limit)).Offset(int(offset)).Find(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]model.Inventory, len(rows))
	for i, x := range rows {
		out[i] = toInventory(x)
	}
	return out, nil
}

// A09 は集計なので docs/05 の Q09a・Q09b と同じ文を Raw で発行する。
func (r *queries) CountSummary(ctx context.Context, warehouseID, ownerID int64) (int64, error) {
	var n int64
	err := r.db.Raw(`SELECT count(DISTINCT item_id) FROM inventories
WHERE warehouse_id = ? AND owner_id = ? AND on_hand_qty > 0`, warehouseID, ownerID).Scan(&n).Error
	return n, err
}

type summaryRow struct {
	ItemID            int64
	SkuCode           string
	ItemName          string
	OnHandQty         int64
	AllocatedQty      int64
	AvailableQty      int64
	HoldQty           int64
	DamagedQty        int64
	LocationCount     int64
	NearestExpiryDate *time.Time
}

func (r *queries) SearchSummary(ctx context.Context, warehouseID, ownerID, limit, offset int64) ([]model.InventorySummary, error) {
	var rows []summaryRow
	err := r.db.Raw(`SELECT it.item_id, it.sku_code, it.item_name,
       sum(i.on_hand_qty) AS on_hand_qty,
       sum(i.allocated_qty) AS allocated_qty,
       sum(CASE WHEN i.status = 'AVAILABLE' THEN i.on_hand_qty - i.allocated_qty ELSE 0 END) AS available_qty,
       sum(CASE WHEN i.status = 'HOLD' THEN i.on_hand_qty ELSE 0 END) AS hold_qty,
       sum(CASE WHEN i.status = 'DAMAGED' THEN i.on_hand_qty ELSE 0 END) AS damaged_qty,
       count(DISTINCT i.location_id) AS location_count,
       min(i.expiry_date) FILTER (WHERE i.status = 'AVAILABLE' AND i.on_hand_qty > i.allocated_qty) AS nearest_expiry_date
FROM inventories i
JOIN items it ON it.item_id = i.item_id
WHERE i.warehouse_id = ? AND i.owner_id = ? AND i.on_hand_qty > 0
GROUP BY it.item_id, it.sku_code, it.item_name
ORDER BY it.sku_code
LIMIT ? OFFSET ?`, warehouseID, ownerID, limit, offset).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]model.InventorySummary, len(rows))
	for i, x := range rows {
		out[i] = model.InventorySummary{
			ItemID: x.ItemID, SkuCode: x.SkuCode, ItemName: x.ItemName, OnHandQty: x.OnHandQty,
			AllocatedQty: x.AllocatedQty, AvailableQty: x.AvailableQty, HoldQty: x.HoldQty, DamagedQty: x.DamagedQty,
			LocationCount: x.LocationCount, NearestExpiryDate: dateP(x.NearestExpiryDate),
		}
	}
	return out, nil
}

func (r *queries) ItemExists(ctx context.Context, itemID int64) (bool, error) {
	return exists(r.db, &Item{}, itemID)
}

func txnFilter(f service.TxnFilter) func(*gorm.DB) *gorm.DB {
	return func(db *gorm.DB) *gorm.DB {
		return db.Where("inventory_transactions.item_id = ? AND inventory_transactions.warehouse_id = ?", f.ItemID, f.WarehouseID).
			Where("inventory_transactions.occurred_at >= ? AND inventory_transactions.occurred_at < ?", f.From, f.To)
	}
}

func (r *queries) CountTransactions(ctx context.Context, f service.TxnFilter) (int64, error) {
	var n int64
	err := r.db.Model(&InventoryTransaction{}).Scopes(txnFilter(f)).Count(&n).Error
	return n, err
}

func (r *queries) SearchTransactions(ctx context.Context, f service.TxnFilter, limit, offset int64) ([]model.Transaction, error) {
	var rows []InventoryTransaction
	err := r.db.InnerJoins("Location").Scopes(txnFilter(f)).
		Order("inventory_transactions.occurred_at DESC, inventory_transactions.txn_id DESC").
		Limit(int(limit)).Offset(int(offset)).Find(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]model.Transaction, len(rows))
	for i, x := range rows {
		out[i] = model.Transaction{
			TxnID: x.TxnID, TxnType: x.TxnType, Qty: int64(x.Qty), LocationCode: x.Location.LocationCode,
			LotNo: model.LotNo(x.LotNo), ExpiryDate: dateP(x.ExpiryDate), RefType: x.RefType, RefID: x.RefID,
			UserID: x.UserID, OccurredAt: jsonx.Timestamp(x.OccurredAt),
		}
	}
	return out, nil
}

func (r *queries) GetOrder(ctx context.Context, orderID int64) (*model.OutboundOrder, error) {
	var o OutboundOrder
	if err := r.db.Take(&o, orderID).Error; err != nil {
		if notFound(err) {
			return nil, nil
		}
		return nil, err
	}
	return &model.OutboundOrder{
		OutboundOrderID: o.OutboundOrderID, WarehouseID: o.WarehouseID, OwnerID: o.OwnerID, OrderNo: o.OrderNo,
		RequestedShipDate: jsonx.Date(o.RequestedShipDate), Priority: int64(o.Priority),
		ShipTo: model.ShipTo{
			Name: o.ShipToName, PostalCode: o.ShipToPostalCode, Prefecture: o.ShipToPrefecture,
			Address: o.ShipToAddress, Phone: o.ShipToPhone,
		},
		Status: o.Status, Version: int64(o.Version),
		AllocatedAt: tsP(o.AllocatedAt), ShippedAt: tsP(o.ShippedAt), CancelledAt: tsP(o.CancelledAt),
		CreatedAt: jsonx.Timestamp(o.CreatedAt), UpdatedAt: jsonx.Timestamp(o.UpdatedAt),
	}, nil
}

func (r *queries) OrderLines(ctx context.Context, orderID int64) ([]model.OutboundOrderLine, error) {
	var rows []OutboundOrderLine
	err := r.db.InnerJoins("Item").Where("outbound_order_lines.outbound_order_id = ?", orderID).
		Order("outbound_order_lines.line_no").Find(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]model.OutboundOrderLine, len(rows))
	for i, x := range rows {
		out[i] = model.OutboundOrderLine{
			OutboundOrderLineID: x.OutboundOrderLineID, LineNo: int64(x.LineNo), ItemID: x.ItemID,
			SkuCode: x.Item.SkuCode, ItemName: x.Item.ItemName, OrderedQty: int64(x.OrderedQty),
			AllocatedQty: int64(x.AllocatedQty), ShippedQty: int64(x.ShippedQty),
		}
	}
	return out, nil
}

// orderAllocations は出荷指示の引当を、在庫・ロケーションと一緒に取る。
func (r *queries) orderAllocations(orderID int64) *gorm.DB {
	return r.db.Joins("JOIN outbound_order_lines ON outbound_order_lines.outbound_order_line_id = allocations.outbound_order_line_id").
		Where("outbound_order_lines.outbound_order_id = ?", orderID)
}

func (r *queries) OrderAllocations(ctx context.Context, orderID int64) ([]service.AllocationView, error) {
	var rows []Allocation
	err := r.orderAllocations(orderID).InnerJoins("Inventory").InnerJoins("Inventory.Location").
		Order("allocations.allocation_id").Find(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]service.AllocationView, len(rows))
	for i, x := range rows {
		out[i] = service.AllocationView{LineID: x.OutboundOrderLineID, Allocation: model.Allocation{
			AllocationID: x.AllocationID, InventoryID: x.InventoryID, LocationCode: x.Inventory.Location.LocationCode,
			LotNo: model.LotNo(x.Inventory.LotNo), ExpiryDate: dateP(x.Inventory.ExpiryDate), Qty: int64(x.Qty),
		}}
	}
	return out, nil
}

// A17 は集計を含むので docs/05 の Q17a・Q17b と同じ文を Raw で発行する。
func (r *queries) CountOrders(ctx context.Context, f service.OrderFilter) (int64, error) {
	var n int64
	err := r.db.Raw(`SELECT count(*) FROM outbound_orders
WHERE warehouse_id = ?
  AND requested_ship_date BETWEEN ? AND ?
  AND (?::bigint IS NULL OR owner_id = ?)
  AND (?::text IS NULL OR status = ?)
  AND (?::text IS NULL OR order_no LIKE ? || '%')`, orderArgs(f)...).Scan(&n).Error
	return n, err
}

// orderArgs は Q17 の引数。NULL かどうかの判定と比較で同じ値を2回ずつ渡す。
func orderArgs(f service.OrderFilter) []any {
	return []any{f.WarehouseID, f.DateFrom.Time(), f.DateTo.Time(),
		f.OwnerID, f.OwnerID, f.Status, f.Status, f.OrderNo, f.OrderNo}
}

type orderSummaryRow struct {
	OutboundOrderID   int64
	WarehouseID       int64
	OwnerID           int64
	OrderNo           string
	RequestedShipDate time.Time
	Priority          int64
	ShipToName        string
	Status            string
	LineCount         int64
	TotalOrderedQty   int64
	CreatedAt         time.Time
}

func (r *queries) SearchOrders(ctx context.Context, f service.OrderFilter, limit, offset int64) ([]model.OutboundOrderSummary, error) {
	var rows []orderSummaryRow
	err := r.db.Raw(`SELECT o.outbound_order_id, o.warehouse_id, o.owner_id, o.order_no, o.requested_ship_date,
       o.priority, o.ship_to_name, o.status,
       s.line_count, s.total_ordered_qty, o.created_at
FROM outbound_orders o
JOIN LATERAL (
  SELECT count(*) AS line_count, sum(ol.ordered_qty) AS total_ordered_qty
  FROM outbound_order_lines ol WHERE ol.outbound_order_id = o.outbound_order_id
) s ON true
WHERE o.warehouse_id = ?
  AND o.requested_ship_date BETWEEN ? AND ?
  AND (?::bigint IS NULL OR o.owner_id = ?)
  AND (?::text IS NULL OR o.status = ?)
  AND (?::text IS NULL OR o.order_no LIKE ? || '%')
ORDER BY o.requested_ship_date, o.priority, o.outbound_order_id
LIMIT ? OFFSET ?`, append(orderArgs(f), limit, offset)...).Scan(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]model.OutboundOrderSummary, len(rows))
	for i, x := range rows {
		out[i] = model.OutboundOrderSummary{
			OutboundOrderID: x.OutboundOrderID, WarehouseID: x.WarehouseID, OwnerID: x.OwnerID, OrderNo: x.OrderNo,
			RequestedShipDate: jsonx.Date(x.RequestedShipDate), Priority: x.Priority, ShipToName: x.ShipToName,
			Status: x.Status, LineCount: x.LineCount, TotalOrderedQty: x.TotalOrderedQty, CreatedAt: jsonx.Timestamp(x.CreatedAt),
		}
	}
	return out, nil
}

// ---------------------------------------------------------------
// 商品
// ---------------------------------------------------------------

func (r *queries) OwnerExists(ctx context.Context, ownerID int64) (bool, error) {
	return exists(r.db, &Owner{}, ownerID)
}

func (r *queries) InsertItem(ctx context.Context, in service.ItemInsert) (model.Item, error) {
	it := Item{
		OwnerID: in.OwnerID, SkuCode: in.SkuCode, ItemName: in.ItemName, JanCode: in.JanCode, CategoryCode: in.CategoryCode,
		UnitPrice: in.UnitPrice, WeightG: int32(in.WeightG), LotManaged: in.LotManaged, ExpiryManaged: in.ExpiryManaged,
		Status: "ACTIVE", Version: 0, CreatedAt: in.Now, UpdatedAt: in.Now,
	}
	if err := r.db.Create(&it).Error; err != nil {
		return model.Item{}, err
	}
	return toItem(it), nil
}

func (r *queries) UpdateItem(ctx context.Context, in service.ItemUpdate) (*model.Item, error) {
	var it Item
	res := r.db.Model(&it).Clauses(clause.Returning{}).
		Where("item_id = ? AND version = ?", in.ItemID, in.Version).
		Updates(map[string]any{
			"item_name": in.ItemName, "jan_code": in.JanCode, "category_code": in.CategoryCode,
			"unit_price": in.UnitPrice, "weight_g": in.WeightG, "status": in.Status,
			"version": gorm.Expr("version + 1"), "updated_at": in.Now,
		})
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, nil
	}
	m := toItem(it)
	return &m, nil
}

// ---------------------------------------------------------------
// 参照チェック
// ---------------------------------------------------------------

func (r *queries) WarehouseExists(ctx context.Context, warehouseID int64) (bool, error) {
	return exists(r.db, &Warehouse{}, warehouseID)
}

func (r *queries) ItemsForRef(ctx context.Context, itemIDs []int64) ([]service.ItemRef, error) {
	var items []Item
	if err := r.db.Where("item_id IN ?", itemIDs).Find(&items).Error; err != nil {
		return nil, err
	}
	out := make([]service.ItemRef, len(items))
	for i, x := range items {
		out[i] = service.ItemRef{ItemID: x.ItemID, OwnerID: x.OwnerID, LotManaged: x.LotManaged, ExpiryManaged: x.ExpiryManaged, Status: x.Status}
	}
	return out, nil
}

// ---------------------------------------------------------------
// 入荷
// ---------------------------------------------------------------

func (r *queries) InsertInboundPlan(ctx context.Context, in service.InboundPlanInsert) (int64, error) {
	p := InboundPlan{
		WarehouseID: in.WarehouseID, OwnerID: in.OwnerID, PlanNo: in.PlanNo, SupplierName: in.SupplierName,
		PlannedDate: in.PlannedDate.Time(), Status: "PLANNED", Version: 0, CreatedBy: in.CreatedBy,
		CreatedAt: in.Now, UpdatedAt: in.Now,
	}
	err := r.db.Create(&p).Error
	return p.InboundPlanID, err
}

func (r *queries) InsertInboundPlanLines(ctx context.Context, planID int64, lines []service.InboundLineInsert) error {
	rows := make([]InboundPlanLine, len(lines))
	for i, l := range lines {
		rows[i] = InboundPlanLine{
			InboundPlanID: planID, LineNo: int32(l.LineNo), ItemID: l.ItemID, LotNo: l.LotNo,
			ExpiryDate: timeP(l.ExpiryDate), PlannedQty: int32(l.PlannedQty), ReceivedQty: 0,
		}
	}
	return r.db.Omit(clause.Associations).Create(&rows).Error
}

func (r *queries) GetInboundPlan(ctx context.Context, planID int64) (model.InboundPlan, error) {
	var p InboundPlan
	if err := r.db.Take(&p, planID).Error; err != nil {
		return model.InboundPlan{}, err
	}
	return model.InboundPlan{
		InboundPlanID: p.InboundPlanID, WarehouseID: p.WarehouseID, OwnerID: p.OwnerID, PlanNo: p.PlanNo,
		SupplierName: p.SupplierName, PlannedDate: jsonx.Date(p.PlannedDate), Status: p.Status, Version: int64(p.Version),
		CreatedAt: jsonx.Timestamp(p.CreatedAt), UpdatedAt: jsonx.Timestamp(p.UpdatedAt),
	}, nil
}

func (r *queries) InboundPlanLines(ctx context.Context, planID int64) ([]model.InboundPlanLine, error) {
	var rows []InboundPlanLine
	err := r.db.InnerJoins("Item").Where("inbound_plan_lines.inbound_plan_id = ?", planID).
		Order("inbound_plan_lines.line_no").Find(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]model.InboundPlanLine, len(rows))
	for i, x := range rows {
		out[i] = model.InboundPlanLine{
			InboundPlanLineID: x.InboundPlanLineID, LineNo: int64(x.LineNo), ItemID: x.ItemID, SkuCode: x.Item.SkuCode,
			LotNo: model.LotNo(x.LotNo), ExpiryDate: dateP(x.ExpiryDate),
			PlannedQty: int64(x.PlannedQty), ReceivedQty: int64(x.ReceivedQty),
		}
	}
	return out, nil
}

func (r *queries) LockInboundPlan(ctx context.Context, planID int64) (*service.PlanLock, error) {
	var p InboundPlan
	if err := r.db.Clauses(forUpdate).Take(&p, planID).Error; err != nil {
		if notFound(err) {
			return nil, nil
		}
		return nil, err
	}
	return &service.PlanLock{InboundPlanID: p.InboundPlanID, WarehouseID: p.WarehouseID, OwnerID: p.OwnerID, Status: p.Status}, nil
}

func (r *queries) InboundPlanLinesRaw(ctx context.Context, planID int64) ([]service.PlanLine, error) {
	var rows []InboundPlanLine
	if err := r.db.Where("inbound_plan_id = ?", planID).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]service.PlanLine, len(rows))
	for i, x := range rows {
		out[i] = service.PlanLine{
			InboundPlanLineID: x.InboundPlanLineID, LineNo: int64(x.LineNo), ItemID: x.ItemID, LotNo: x.LotNo,
			ExpiryDate: dateP(x.ExpiryDate), PlannedQty: int64(x.PlannedQty), ReceivedQty: int64(x.ReceivedQty),
		}
	}
	return out, nil
}

func (r *queries) LocationsByCodes(ctx context.Context, warehouseID int64, codes []string) ([]service.LocationRow, error) {
	var rows []Location
	if err := r.db.Where("warehouse_id = ? AND location_code IN ?", warehouseID, codes).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]service.LocationRow, len(rows))
	for i, x := range rows {
		out[i] = service.LocationRow{LocationID: x.LocationID, LocationCode: x.LocationCode, IsActive: x.IsActive}
	}
	return out, nil
}

// byKey は在庫行の一意キー（location, owner, item, lot, expiry, status）で絞る。
func byKey(db *gorm.DB, locationID, ownerID, itemID int64, lotNo string, expiry *jsonx.Date, status string) *gorm.DB {
	db = db.Where("location_id = ? AND owner_id = ? AND item_id = ? AND lot_no = ?", locationID, ownerID, itemID, lotNo)
	if expiry == nil {
		db = db.Where("expiry_date IS NULL")
	} else {
		db = db.Where("expiry_date = ?", expiry.Time())
	}
	return db.Where("status = ?", status)
}

// ReceiveInventory は在庫行を行ロック付きで取得し、無ければ作り、あれば加算する（docs/06）。
// 同時に作られて一意制約違反になったときは、service がトランザクションをやり直す。
func (r *queries) ReceiveInventory(ctx context.Context, in service.InventoryReceive) (int64, error) {
	var inv Inventory
	res := byKey(r.db.Clauses(forUpdate), in.LocationID, in.OwnerID, in.ItemID, in.LotNo, in.ExpiryDate, "AVAILABLE").
		Limit(1).Find(&inv)
	if res.Error != nil {
		return 0, res.Error
	}
	if res.RowsAffected == 0 {
		inv = Inventory{
			WarehouseID: in.WarehouseID, LocationID: in.LocationID, OwnerID: in.OwnerID, ItemID: in.ItemID,
			LotNo: in.LotNo, ExpiryDate: timeP(in.ExpiryDate), Status: "AVAILABLE", OnHandQty: int32(in.Qty),
			AllocatedQty: 0, Version: 0, CreatedAt: in.Now, UpdatedAt: in.Now,
		}
		err := r.db.Omit(clause.Associations).Create(&inv).Error
		return inv.InventoryID, err
	}
	err := r.db.Model(&inv).Updates(map[string]any{
		"on_hand_qty": gorm.Expr("on_hand_qty + ?", in.Qty), "version": gorm.Expr("version + 1"), "updated_at": in.Now,
	}).Error
	return inv.InventoryID, err
}

func newTxn(t service.Txn, typ, refType string) InventoryTransaction {
	return InventoryTransaction{
		WarehouseID: t.WarehouseID, OwnerID: t.OwnerID, ItemID: t.ItemID, LocationID: t.LocationID,
		InventoryID: t.InventoryID, LotNo: t.LotNo, ExpiryDate: timeP(t.ExpiryDate), TxnType: typ, Qty: int32(t.Qty),
		RefType: &refType, RefID: t.RefID, UserID: t.UserID, OccurredAt: t.OccurredAt,
	}
}

func (r *queries) InsertReceiveTxn(ctx context.Context, t service.Txn) error {
	x := newTxn(t, "RECEIVE", "INBOUND_PLAN")
	return r.db.Omit(clause.Associations).Create(&x).Error
}

func (r *queries) AddReceivedQty(ctx context.Context, lineID int64, qty int64) error {
	return r.db.Model(&InboundPlanLine{InboundPlanLineID: lineID}).
		Update("received_qty", gorm.Expr("received_qty + ?", qty)).Error
}

func (r *queries) UpdateInboundPlanStatus(ctx context.Context, planID int64, status string, now time.Time) error {
	return r.db.Model(&InboundPlan{InboundPlanID: planID}).Updates(map[string]any{
		"status": status, "version": gorm.Expr("version + 1"), "updated_at": now,
	}).Error
}

// ---------------------------------------------------------------
// 移動
// ---------------------------------------------------------------

func (r *queries) GetInventory(ctx context.Context, inventoryID int64) (*service.InventoryKey, error) {
	var x Inventory
	if err := r.db.Take(&x, inventoryID).Error; err != nil {
		if notFound(err) {
			return nil, nil
		}
		return nil, err
	}
	return &service.InventoryKey{
		InventoryID: x.InventoryID, WarehouseID: x.WarehouseID, LocationID: x.LocationID, OwnerID: x.OwnerID,
		ItemID: x.ItemID, LotNo: x.LotNo, ExpiryDate: dateP(x.ExpiryDate), Status: x.Status,
	}, nil
}

func (r *queries) FindLocation(ctx context.Context, warehouseID int64, code string) (*service.LocationRow, error) {
	var l Location
	if err := r.db.Where("warehouse_id = ? AND location_code = ?", warehouseID, code).Take(&l).Error; err != nil {
		if notFound(err) {
			return nil, nil
		}
		return nil, err
	}
	return &service.LocationRow{LocationID: l.LocationID, LocationCode: l.LocationCode, IsActive: l.IsActive}, nil
}

// CreateInventoryIfAbsent は移動先の在庫行を探し、無ければ数量0で作る。戻り値の bool は ID が決まったかどうか。
// 行ロックは LockInventoryPair で主キーの昇順に取るので、ここでは取らない。
func (r *queries) CreateInventoryIfAbsent(ctx context.Context, k service.InventoryKey, now time.Time) (int64, bool, error) {
	var inv Inventory
	res := byKey(r.db, k.LocationID, k.OwnerID, k.ItemID, k.LotNo, k.ExpiryDate, k.Status).Limit(1).Find(&inv)
	if res.Error != nil {
		return 0, false, res.Error
	}
	if res.RowsAffected > 0 {
		return inv.InventoryID, true, nil
	}
	inv = Inventory{
		WarehouseID: k.WarehouseID, LocationID: k.LocationID, OwnerID: k.OwnerID, ItemID: k.ItemID, LotNo: k.LotNo,
		ExpiryDate: timeP(k.ExpiryDate), Status: k.Status, OnHandQty: 0, AllocatedQty: 0, Version: 0,
		CreatedAt: now, UpdatedAt: now,
	}
	if err := r.db.Omit(clause.Associations).Create(&inv).Error; err != nil {
		return 0, false, err
	}
	return inv.InventoryID, true, nil
}

func (r *queries) FindInventoryByKey(ctx context.Context, k service.InventoryKey) (int64, error) {
	var inv Inventory
	err := byKey(r.db, k.LocationID, k.OwnerID, k.ItemID, k.LotNo, k.ExpiryDate, k.Status).Take(&inv).Error
	return inv.InventoryID, err
}

func (r *queries) LockInventoryPair(ctx context.Context, id1, id2 int64) ([]service.InventoryQty, error) {
	var rows []Inventory
	if err := r.db.Clauses(forUpdate).Where("inventory_id IN ?", []int64{id1, id2}).Order("inventory_id").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]service.InventoryQty, len(rows))
	for i, x := range rows {
		out[i] = service.InventoryQty{InventoryID: x.InventoryID, OnHandQty: int64(x.OnHandQty), AllocatedQty: int64(x.AllocatedQty)}
	}
	return out, nil
}

func (r *queries) AddOnHand(ctx context.Context, inventoryID int64, delta int64, now time.Time) error {
	return r.db.Model(&Inventory{InventoryID: inventoryID}).Updates(map[string]any{
		"on_hand_qty": gorm.Expr("on_hand_qty + ?", delta), "version": gorm.Expr("version + 1"), "updated_at": now,
	}).Error
}

func (r *queries) InsertMoveTxns(ctx context.Context, out service.Txn, in service.Txn) error {
	rows := []InventoryTransaction{newTxn(out, "MOVE_OUT", "INVENTORY_MOVE"), newTxn(in, "MOVE_IN", "INVENTORY_MOVE")}
	return r.db.Omit(clause.Associations).Create(&rows).Error
}

func (r *queries) InventoryPairView(ctx context.Context, id1, id2 int64) ([]model.Inventory, error) {
	var rows []Inventory
	err := r.db.InnerJoins("Location").InnerJoins("Item").Where("inventories.inventory_id IN ?", []int64{id1, id2}).Find(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]model.Inventory, len(rows))
	for i, x := range rows {
		out[i] = toInventory(x)
	}
	return out, nil
}

// ---------------------------------------------------------------
// 出荷
// ---------------------------------------------------------------

func (r *queries) InsertOrder(ctx context.Context, in service.OrderInsert) (int64, error) {
	o := OutboundOrder{
		WarehouseID: in.WarehouseID, OwnerID: in.OwnerID, OrderNo: in.OrderNo, RequestedShipDate: in.RequestedShipDate.Time(),
		Priority: int16(in.Priority), ShipToName: in.ShipTo.Name, ShipToPostalCode: in.ShipTo.PostalCode,
		ShipToPrefecture: in.ShipTo.Prefecture, ShipToAddress: in.ShipTo.Address, ShipToPhone: in.ShipTo.Phone,
		Status: "RECEIVED", Version: 0, CreatedBy: in.CreatedBy, CreatedAt: in.Now, UpdatedAt: in.Now,
	}
	err := r.db.Create(&o).Error
	return o.OutboundOrderID, err
}

func (r *queries) InsertOrderLines(ctx context.Context, orderID int64, lines []service.OrderLineInsert) error {
	rows := make([]OutboundOrderLine, len(lines))
	for i, l := range lines {
		rows[i] = OutboundOrderLine{OutboundOrderID: orderID, LineNo: int32(l.LineNo), ItemID: l.ItemID, OrderedQty: int32(l.OrderedQty)}
	}
	return r.db.Omit(clause.Associations).Create(&rows).Error
}

func (r *queries) ExistingWarehouses(ctx context.Context, ids []int64) ([]int64, error) {
	var out []int64
	err := r.db.Model(&Warehouse{}).Where("warehouse_id IN ?", ids).Pluck("warehouse_id", &out).Error
	return out, err
}

func (r *queries) ExistingOwners(ctx context.Context, ids []int64) ([]int64, error) {
	var out []int64
	err := r.db.Model(&Owner{}).Where("owner_id IN ?", ids).Pluck("owner_id", &out).Error
	return out, err
}

func (r *queries) ExistingOrderNos(ctx context.Context, ownerIDs []int64, orderNos []string) ([]service.OwnerOrderNo, error) {
	pairs := make([][]any, len(ownerIDs))
	for i := range ownerIDs {
		pairs[i] = []any{ownerIDs[i], orderNos[i]}
	}
	var rows []OutboundOrder
	if err := r.db.Select("owner_id", "order_no").Where("(owner_id, order_no) IN ?", pairs).Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]service.OwnerOrderNo, len(rows))
	for i, x := range rows {
		out[i] = service.OwnerOrderNo{OwnerID: x.OwnerID, OrderNo: x.OrderNo}
	}
	return out, nil
}

func (r *queries) lockOrder(orderID int64) (*service.OrderLock, error) {
	var o OutboundOrder
	if err := r.db.Clauses(forUpdate).Take(&o, orderID).Error; err != nil {
		if notFound(err) {
			return nil, nil
		}
		return nil, err
	}
	return &service.OrderLock{
		OutboundOrderID: o.OutboundOrderID, WarehouseID: o.WarehouseID, OwnerID: o.OwnerID,
		RequestedShipDate: jsonx.Date(o.RequestedShipDate), Status: o.Status,
	}, nil
}

func (r *queries) LockOrderForAllocate(ctx context.Context, orderID int64) (*service.OrderLock, error) {
	return r.lockOrder(orderID)
}

func (r *queries) LockCandidates(ctx context.Context, warehouseID, ownerID int64, itemIDs []int64, shipDate jsonx.Date) ([]service.Candidate, error) {
	var rows []Inventory
	err := r.db.InnerJoins("Location").
		Clauses(clause.Locking{Strength: clause.LockingStrengthUpdate, Table: clause.Table{Name: "inventories"}}).
		Where("inventories.warehouse_id = ? AND inventories.owner_id = ? AND inventories.item_id IN ?", warehouseID, ownerID, itemIDs).
		Where("inventories.status = 'AVAILABLE' AND inventories.on_hand_qty > inventories.allocated_qty").
		Where(`"Location".location_type IN ('PICK', 'RESERVE') AND "Location".is_active`).
		Where("(inventories.expiry_date IS NULL OR inventories.expiry_date > ?)", shipDate.Time()).
		Order("inventories.inventory_id").Find(&rows).Error
	if err != nil {
		return nil, err
	}
	out := make([]service.Candidate, len(rows))
	for i, x := range rows {
		out[i] = service.Candidate{
			InventoryID: x.InventoryID, ItemID: x.ItemID, ExpiryDate: dateP(x.ExpiryDate), LocationType: x.Location.LocationType,
			LocationCode: x.Location.LocationCode, OnHandQty: int64(x.OnHandQty), AllocatedQty: int64(x.AllocatedQty),
		}
	}
	return out, nil
}

func (r *queries) AddAllocated(ctx context.Context, inventoryID int64, qty int64, now time.Time) error {
	return r.db.Model(&Inventory{InventoryID: inventoryID}).Updates(map[string]any{
		"allocated_qty": gorm.Expr("allocated_qty + ?", qty), "version": gorm.Expr("version + 1"), "updated_at": now,
	}).Error
}

func (r *queries) InsertAllocations(ctx context.Context, lineIDs, inventoryIDs []int64, qtys []int64, now time.Time) error {
	rows := make([]Allocation, len(lineIDs))
	for i := range lineIDs {
		rows[i] = Allocation{OutboundOrderLineID: lineIDs[i], InventoryID: inventoryIDs[i], Qty: int32(qtys[i]), CreatedAt: now}
	}
	return r.db.Omit(clause.Associations).Create(&rows).Error
}

func (r *queries) SetLineAllocated(ctx context.Context, lineID int64) error {
	return r.db.Model(&OutboundOrderLine{OutboundOrderLineID: lineID}).Update("allocated_qty", gorm.Expr("ordered_qty")).Error
}

func (r *queries) markOrder(orderID int64, status, stampColumn string, now time.Time) error {
	return r.db.Model(&OutboundOrder{OutboundOrderID: orderID}).Updates(map[string]any{
		"status": status, stampColumn: now, "version": gorm.Expr("version + 1"), "updated_at": now,
	}).Error
}

func (r *queries) MarkAllocated(ctx context.Context, orderID int64, now time.Time) error {
	return r.markOrder(orderID, "ALLOCATED", "allocated_at", now)
}

func (r *queries) LockOrderForShip(ctx context.Context, orderID int64) (*service.OrderLock, error) {
	return r.lockOrder(orderID)
}

func (r *queries) OrderAllocationsForUpdate(ctx context.Context, orderID int64) ([]service.AllocationRow, error) {
	var rows []Allocation
	if err := r.orderAllocations(orderID).Order("allocations.inventory_id, allocations.allocation_id").Find(&rows).Error; err != nil {
		return nil, err
	}
	out := make([]service.AllocationRow, len(rows))
	for i, x := range rows {
		out[i] = service.AllocationRow{AllocationID: x.AllocationID, InventoryID: x.InventoryID, Qty: int64(x.Qty)}
	}
	return out, nil
}

func (r *queries) lockInventories(ids []int64) ([]Inventory, error) {
	var rows []Inventory
	err := r.db.Clauses(forUpdate).Where("inventory_id IN ?", ids).Order("inventory_id").Find(&rows).Error
	return rows, err
}

func (r *queries) LockInventoriesForShip(ctx context.Context, ids []int64) ([]service.InventoryKey, error) {
	rows, err := r.lockInventories(ids)
	if err != nil {
		return nil, err
	}
	out := make([]service.InventoryKey, len(rows))
	for i, x := range rows {
		out[i] = service.InventoryKey{
			InventoryID: x.InventoryID, WarehouseID: x.WarehouseID, OwnerID: x.OwnerID, ItemID: x.ItemID,
			LocationID: x.LocationID, LotNo: x.LotNo, ExpiryDate: dateP(x.ExpiryDate),
		}
	}
	return out, nil
}

func (r *queries) ShipInventory(ctx context.Context, inventoryID int64, qty int64, now time.Time) error {
	return r.db.Model(&Inventory{InventoryID: inventoryID}).Updates(map[string]any{
		"on_hand_qty": gorm.Expr("on_hand_qty - ?", qty), "allocated_qty": gorm.Expr("allocated_qty - ?", qty),
		"version": gorm.Expr("version + 1"), "updated_at": now,
	}).Error
}

func (r *queries) InsertShipTxn(ctx context.Context, t service.Txn) error {
	x := newTxn(t, "SHIP", "OUTBOUND_ORDER")
	return r.db.Omit(clause.Associations).Create(&x).Error
}

func (r *queries) SetShippedQty(ctx context.Context, orderID int64) error {
	return r.db.Model(&OutboundOrderLine{}).Where("outbound_order_id = ?", orderID).
		Update("shipped_qty", gorm.Expr("allocated_qty")).Error
}

func (r *queries) MarkShipped(ctx context.Context, orderID int64, now time.Time) error {
	return r.markOrder(orderID, "SHIPPED", "shipped_at", now)
}

func (r *queries) LockOrderForCancel(ctx context.Context, orderID int64) (*service.OrderLock, error) {
	return r.lockOrder(orderID)
}

func (r *queries) LockInventoryIDs(ctx context.Context, ids []int64) error {
	_, err := r.lockInventories(ids)
	return err
}

func (r *queries) SubAllocated(ctx context.Context, inventoryID int64, qty int64, now time.Time) error {
	return r.db.Model(&Inventory{InventoryID: inventoryID}).Updates(map[string]any{
		"allocated_qty": gorm.Expr("allocated_qty - ?", qty), "version": gorm.Expr("version + 1"), "updated_at": now,
	}).Error
}

func (r *queries) DeleteAllocations(ctx context.Context, orderID int64) error {
	lines := r.db.Model(&OutboundOrderLine{}).Select("outbound_order_line_id").Where("outbound_order_id = ?", orderID)
	return r.db.Where("outbound_order_line_id IN (?)", lines).Delete(&Allocation{}).Error
}

func (r *queries) ResetLineAllocated(ctx context.Context, orderID int64) error {
	return r.db.Model(&OutboundOrderLine{}).Where("outbound_order_id = ?", orderID).Update("allocated_qty", 0).Error
}

func (r *queries) MarkCancelled(ctx context.Context, orderID int64, now time.Time) error {
	return r.markOrder(orderID, "CANCELLED", "cancelled_at", now)
}
