package sqlcrepo

// Q05・Q08・Q17 は NULL を渡す引数がある。sqlc.narg で書くと LIMIT と OFFSET の
// プレースホルダー番号が入れ替わり、pg_stat_statements で別の文として数えられてしまう。
// そのためこの6文だけは docs/05_標準SQL.md の文を pgx で直接発行する。

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"

	"github.com/isksss/java-go-api-benchmark/go/internal/jsonx"
	"github.com/isksss/java-go-api-benchmark/go/internal/model"
	"github.com/isksss/java-go-api-benchmark/go/internal/service"
)

const q05aCountItems = `SELECT count(*) FROM items
WHERE owner_id = $1
  AND ($2::text IS NULL OR sku_code LIKE $2 || '%' OR item_name LIKE '%' || $2 || '%')
  AND ($3::text IS NULL OR status = $3)`

const q05bSearchItems = `SELECT item_id, owner_id, sku_code, item_name, jan_code, category_code, unit_price,
       weight_g, lot_managed, expiry_managed, status, version, created_at, updated_at
FROM items
WHERE owner_id = $1
  AND ($2::text IS NULL OR sku_code LIKE $2 || '%' OR item_name LIKE '%' || $2 || '%')
  AND ($3::text IS NULL OR status = $3)
ORDER BY sku_code
LIMIT $4 OFFSET $5`

const q08aCountInventories = `SELECT count(*)
FROM inventories i
JOIN locations l ON l.location_id = i.location_id
WHERE i.warehouse_id = $1
  AND ($2::bigint IS NULL OR i.owner_id = $2)
  AND ($3::bigint IS NULL OR i.item_id = $3)
  AND ($4::text IS NULL OR l.location_code LIKE $4 || '%')
  AND ($5::text IS NULL OR i.lot_no = $5)
  AND ($6::text IS NULL OR i.status = $6)
  AND ($7::date IS NULL OR i.expiry_date < $7)
  AND ($8::boolean OR i.on_hand_qty > 0)`

const q08bSearchInventories = `SELECT i.inventory_id, i.warehouse_id, i.location_id, l.location_code, i.owner_id,
       i.item_id, it.sku_code, it.item_name, i.lot_no, i.expiry_date, i.status,
       i.on_hand_qty, i.allocated_qty, i.updated_at
FROM inventories i
JOIN locations l ON l.location_id = i.location_id
JOIN items it ON it.item_id = i.item_id
WHERE i.warehouse_id = $1
  AND ($2::bigint IS NULL OR i.owner_id = $2)
  AND ($3::bigint IS NULL OR i.item_id = $3)
  AND ($4::text IS NULL OR l.location_code LIKE $4 || '%')
  AND ($5::text IS NULL OR i.lot_no = $5)
  AND ($6::text IS NULL OR i.status = $6)
  AND ($7::date IS NULL OR i.expiry_date < $7)
  AND ($8::boolean OR i.on_hand_qty > 0)
ORDER BY l.location_code, i.inventory_id
LIMIT $9 OFFSET $10`

const q17aCountOrders = `SELECT count(*) FROM outbound_orders
WHERE warehouse_id = $1
  AND requested_ship_date BETWEEN $2 AND $3
  AND ($4::bigint IS NULL OR owner_id = $4)
  AND ($5::text IS NULL OR status = $5)
  AND ($6::text IS NULL OR order_no LIKE $6 || '%')`

const q17bSearchOrders = `SELECT o.outbound_order_id, o.warehouse_id, o.owner_id, o.order_no, o.requested_ship_date,
       o.priority, o.ship_to_name, o.status,
       s.line_count, s.total_ordered_qty, o.created_at
FROM outbound_orders o
JOIN LATERAL (
  SELECT count(*) AS line_count, sum(ol.ordered_qty) AS total_ordered_qty
  FROM outbound_order_lines ol WHERE ol.outbound_order_id = o.outbound_order_id
) s ON true
WHERE o.warehouse_id = $1
  AND o.requested_ship_date BETWEEN $2 AND $3
  AND ($4::bigint IS NULL OR o.owner_id = $4)
  AND ($5::text IS NULL OR o.status = $5)
  AND ($6::text IS NULL OR o.order_no LIKE $6 || '%')
ORDER BY o.requested_ship_date, o.priority, o.outbound_order_id
LIMIT $7 OFFSET $8`

func (r *queries) count(ctx context.Context, sql string, args ...any) (int64, error) {
	var n int64
	err := r.conn.QueryRow(ctx, sql, args...).Scan(&n)
	return n, err
}

func (r *queries) CountItems(ctx context.Context, f service.ItemFilter) (int64, error) {
	return r.count(ctx, q05aCountItems, f.OwnerID, text(f.Keyword), text(f.Status))
}

func (r *queries) SearchItems(ctx context.Context, f service.ItemFilter, limit, offset int64) ([]model.Item, error) {
	rows, err := r.conn.Query(ctx, q05bSearchItems, f.OwnerID, text(f.Keyword), text(f.Status), limit, offset)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.Item, error) {
		var (
			it      model.Item
			jan     pgtype.Text
			price   pgtype.Numeric
			weight  int32
			version int32
			c, u    pgtype.Timestamptz
		)
		err := row.Scan(&it.ItemID, &it.OwnerID, &it.SkuCode, &it.ItemName, &jan, &it.CategoryCode, &price,
			&weight, &it.LotManaged, &it.ExpiryManaged, &it.Status, &version, &c, &u)
		it.JanCode, it.UnitPrice, it.WeightG, it.Version = fromText(jan), fromNumeric(price), int64(weight), int64(version)
		it.CreatedAt, it.UpdatedAt = jsonx.Timestamp(c.Time), jsonx.Timestamp(u.Time)
		return it, err
	})
}

func inventoryArgs(f service.InventoryFilter) []any {
	return []any{f.WarehouseID, int8p(f.OwnerID), int8p(f.ItemID), text(f.LocationCode), text(f.LotNo),
		text(f.Status), dateP(f.ExpiryBefore), f.IncludeZero}
}

func (r *queries) CountInventories(ctx context.Context, f service.InventoryFilter) (int64, error) {
	return r.count(ctx, q08aCountInventories, inventoryArgs(f)...)
}

func (r *queries) SearchInventories(ctx context.Context, f service.InventoryFilter, limit, offset int64) ([]model.Inventory, error) {
	rows, err := r.conn.Query(ctx, q08bSearchInventories, append(inventoryArgs(f), limit, offset)...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.Inventory, error) {
		var (
			id, wh, locID, owner, item int64
			locCode, sku, name, lot    string
			status                     string
			exp                        pgtype.Date
			onHand, alloc              int32
			updated                    pgtype.Timestamptz
		)
		err := row.Scan(&id, &wh, &locID, &locCode, &owner, &item, &sku, &name, &lot, &exp, &status, &onHand, &alloc, &updated)
		return inventoryView(id, wh, locID, locCode, owner, item, sku, name, lot, exp, status, onHand, alloc, updated.Time), err
	})
}

func orderArgs(f service.OrderFilter) []any {
	return []any{f.WarehouseID, date(f.DateFrom), date(f.DateTo), int8p(f.OwnerID), text(f.Status), text(f.OrderNo)}
}

func (r *queries) CountOrders(ctx context.Context, f service.OrderFilter) (int64, error) {
	return r.count(ctx, q17aCountOrders, orderArgs(f)...)
}

func (r *queries) SearchOrders(ctx context.Context, f service.OrderFilter, limit, offset int64) ([]model.OutboundOrderSummary, error) {
	rows, err := r.conn.Query(ctx, q17bSearchOrders, append(orderArgs(f), limit, offset)...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (model.OutboundOrderSummary, error) {
		var (
			o        model.OutboundOrderSummary
			shipDate pgtype.Date
			priority int16
			created  pgtype.Timestamptz
		)
		err := row.Scan(&o.OutboundOrderID, &o.WarehouseID, &o.OwnerID, &o.OrderNo, &shipDate, &priority,
			&o.ShipToName, &o.Status, &o.LineCount, &o.TotalOrderedQty, &created)
		o.RequestedShipDate, o.Priority, o.CreatedAt = jsonx.Date(shipDate.Time), int64(priority), jsonx.Timestamp(created.Time)
		return o, err
	})
}
