-- docs/05_標準SQL.md の文をそのまま書く（変えてよいのはプレースホルダーと空白・改行だけ）
-- Q05・Q08・Q17 は NULL を渡す引数があり、sqlc.narg を使うと LIMIT/OFFSET の番号が入れ替わってしまうため
-- internal/repository/sqlcrepo/search.go に pgx で直接書いている

-- name: Q01aFindUser :one
SELECT user_id, password_hash, role, is_active
FROM users WHERE login_id = $1;

-- name: Q01bUserWarehouses :many
SELECT warehouse_id FROM user_warehouses
WHERE user_id = $1 ORDER BY warehouse_id;

-- name: Q02Ping :one
SELECT 1;

-- name: Q04GetItem :one
SELECT item_id, owner_id, sku_code, item_name, jan_code, category_code, unit_price,
       weight_g, lot_managed, expiry_managed, status, version, created_at, updated_at
FROM items WHERE item_id = $1;

-- name: Q09aCountSummary :one
SELECT count(DISTINCT item_id) FROM inventories
WHERE warehouse_id = $1 AND owner_id = $2 AND on_hand_qty > 0;

-- name: Q09bSearchSummary :many
SELECT it.item_id, it.sku_code, it.item_name,
       sum(i.on_hand_qty) AS on_hand_qty,
       sum(i.allocated_qty) AS allocated_qty,
       sum(CASE WHEN i.status = 'AVAILABLE' THEN i.on_hand_qty - i.allocated_qty ELSE 0 END) AS available_qty,
       sum(CASE WHEN i.status = 'HOLD' THEN i.on_hand_qty ELSE 0 END) AS hold_qty,
       sum(CASE WHEN i.status = 'DAMAGED' THEN i.on_hand_qty ELSE 0 END) AS damaged_qty,
       count(DISTINCT i.location_id) AS location_count,
       min(i.expiry_date) FILTER (WHERE i.status = 'AVAILABLE' AND i.on_hand_qty > i.allocated_qty) AS nearest_expiry_date
FROM inventories i
JOIN items it ON it.item_id = i.item_id
WHERE i.warehouse_id = $1 AND i.owner_id = $2 AND i.on_hand_qty > 0
GROUP BY it.item_id, it.sku_code, it.item_name
ORDER BY it.sku_code
LIMIT $3 OFFSET $4;

-- name: Q10aItemExists :one
SELECT 1 FROM items WHERE item_id = $1;

-- name: Q10bCountTransactions :one
SELECT count(*) FROM inventory_transactions
WHERE item_id = $1 AND warehouse_id = $2 AND occurred_at >= $3 AND occurred_at < $4;

-- name: Q10cSearchTransactions :many
SELECT t.txn_id, t.txn_type, t.qty, l.location_code, t.lot_no, t.expiry_date,
       t.ref_type, t.ref_id, t.user_id, t.occurred_at
FROM inventory_transactions t
JOIN locations l ON l.location_id = t.location_id
WHERE t.item_id = $1 AND t.warehouse_id = $2 AND t.occurred_at >= $3 AND t.occurred_at < $4
ORDER BY t.occurred_at DESC, t.txn_id DESC
LIMIT $5 OFFSET $6;

-- name: Q16aGetOrder :one
SELECT outbound_order_id, warehouse_id, owner_id, order_no, requested_ship_date, priority,
       ship_to_name, ship_to_postal_code, ship_to_prefecture, ship_to_address, ship_to_phone,
       status, version, allocated_at, shipped_at, cancelled_at, created_at, updated_at
FROM outbound_orders WHERE outbound_order_id = $1;

-- name: Q16bOrderLines :many
SELECT ol.outbound_order_line_id, ol.line_no, ol.item_id, it.sku_code, it.item_name,
       ol.ordered_qty, ol.allocated_qty, ol.shipped_qty
FROM outbound_order_lines ol
JOIN items it ON it.item_id = ol.item_id
WHERE ol.outbound_order_id = $1
ORDER BY ol.line_no;

-- name: Q16cOrderAllocations :many
SELECT a.outbound_order_line_id, a.allocation_id, a.inventory_id, l.location_code,
       i.lot_no, i.expiry_date, a.qty
FROM allocations a
JOIN outbound_order_lines ol ON ol.outbound_order_line_id = a.outbound_order_line_id
JOIN inventories i ON i.inventory_id = a.inventory_id
JOIN locations l ON l.location_id = i.location_id
WHERE ol.outbound_order_id = $1
ORDER BY a.allocation_id;

-- name: Q06aOwnerExists :one
SELECT 1 FROM owners WHERE owner_id = $1;

-- name: Q06bInsertItem :one
INSERT INTO items (owner_id, sku_code, item_name, jan_code, category_code, unit_price,
                   weight_g, lot_managed, expiry_managed, status, version, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, 'ACTIVE', 0, $10, $10)
RETURNING item_id, owner_id, sku_code, item_name, jan_code, category_code, unit_price,
          weight_g, lot_managed, expiry_managed, status, version, created_at, updated_at;

-- name: Q07aUpdateItem :one
UPDATE items
SET item_name = $2, jan_code = $3, category_code = $4, unit_price = $5, weight_g = $6,
    status = $7, version = version + 1, updated_at = $9
WHERE item_id = $1 AND version = $8
RETURNING item_id, owner_id, sku_code, item_name, jan_code, category_code, unit_price,
          weight_g, lot_managed, expiry_managed, status, version, created_at, updated_at;

-- name: R01WarehouseExists :one
SELECT 1 FROM warehouses WHERE warehouse_id = $1;

-- name: R03ItemsForRef :many
SELECT item_id, owner_id, lot_managed, expiry_managed, status
FROM items WHERE item_id = ANY($1::bigint[]);

-- name: Q11aInsertInboundPlan :one
INSERT INTO inbound_plans (warehouse_id, owner_id, plan_no, supplier_name, planned_date,
                           status, version, created_by, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, 'PLANNED', 0, $6, $7, $7)
RETURNING inbound_plan_id;

-- name: Q11bInsertInboundPlanLines :exec
INSERT INTO inbound_plan_lines (inbound_plan_id, line_no, item_id, lot_no, expiry_date, planned_qty, received_qty)
SELECT $1, u.line_no, u.item_id, u.lot_no, u.expiry_date, u.planned_qty, 0
FROM unnest($2::int[], $3::bigint[], $4::text[], $5::date[], $6::int[])
     AS u(line_no, item_id, lot_no, expiry_date, planned_qty);

-- name: Q11cGetInboundPlan :one
SELECT inbound_plan_id, warehouse_id, owner_id, plan_no, supplier_name, planned_date,
       status, version, created_at, updated_at
FROM inbound_plans WHERE inbound_plan_id = $1;

-- name: Q11dInboundPlanLines :many
SELECT pl.inbound_plan_line_id, pl.line_no, pl.item_id, it.sku_code, pl.lot_no,
       pl.expiry_date, pl.planned_qty, pl.received_qty
FROM inbound_plan_lines pl
JOIN items it ON it.item_id = pl.item_id
WHERE pl.inbound_plan_id = $1
ORDER BY pl.line_no;

-- name: Q12aLockInboundPlan :one
SELECT inbound_plan_id, warehouse_id, owner_id, status
FROM inbound_plans WHERE inbound_plan_id = $1 FOR UPDATE;

-- name: Q12bInboundPlanLinesRaw :many
SELECT inbound_plan_line_id, line_no, item_id, lot_no, expiry_date, planned_qty, received_qty
FROM inbound_plan_lines WHERE inbound_plan_id = $1;

-- name: Q12cLocationsByCodes :many
SELECT location_id, location_code, is_active
FROM locations WHERE warehouse_id = $1 AND location_code = ANY($2::text[]);

-- name: Q12dUpsertInventory :one
INSERT INTO inventories (warehouse_id, location_id, owner_id, item_id, lot_no, expiry_date,
                         status, on_hand_qty, allocated_qty, version, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, 'AVAILABLE', $7, 0, 0, $8, $8)
ON CONFLICT ON CONSTRAINT uq_inventories_key
DO UPDATE SET on_hand_qty = inventories.on_hand_qty + EXCLUDED.on_hand_qty,
              version = inventories.version + 1,
              updated_at = EXCLUDED.updated_at
RETURNING inventory_id;

-- name: Q12eInsertReceiveTxn :exec
INSERT INTO inventory_transactions (warehouse_id, owner_id, item_id, location_id, inventory_id,
                                    lot_no, expiry_date, txn_type, qty, ref_type, ref_id, user_id, occurred_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, 'RECEIVE', $8, 'INBOUND_PLAN', $9, $10, $11);

-- name: Q12fAddReceivedQty :exec
UPDATE inbound_plan_lines SET received_qty = received_qty + $2
WHERE inbound_plan_line_id = $1;

-- name: Q12gUpdateInboundPlanStatus :exec
UPDATE inbound_plans SET status = $2, version = version + 1, updated_at = $3
WHERE inbound_plan_id = $1;

-- name: Q13aGetInventory :one
SELECT inventory_id, warehouse_id, location_id, owner_id, item_id, lot_no, expiry_date, status
FROM inventories WHERE inventory_id = $1;

-- name: Q13bFindLocation :one
SELECT location_id, is_active FROM locations WHERE warehouse_id = $1 AND location_code = $2;

-- name: Q13cCreateInventoryIfAbsent :one
INSERT INTO inventories (warehouse_id, location_id, owner_id, item_id, lot_no, expiry_date,
                         status, on_hand_qty, allocated_qty, version, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, 0, 0, 0, $8, $8)
ON CONFLICT ON CONSTRAINT uq_inventories_key DO NOTHING
RETURNING inventory_id;

-- name: Q13dFindInventoryByKey :one
SELECT inventory_id FROM inventories
WHERE location_id = $1 AND owner_id = $2 AND item_id = $3 AND lot_no = $4
  AND expiry_date IS NOT DISTINCT FROM $5 AND status = $6;

-- name: Q13eLockInventoryPair :many
SELECT inventory_id, on_hand_qty, allocated_qty
FROM inventories WHERE inventory_id IN ($1, $2)
ORDER BY inventory_id FOR UPDATE;

-- name: Q13fAddOnHand :exec
UPDATE inventories SET on_hand_qty = on_hand_qty + $2, version = version + 1, updated_at = $3
WHERE inventory_id = $1;

-- name: Q13gInsertMoveTxns :exec
INSERT INTO inventory_transactions (warehouse_id, owner_id, item_id, location_id, inventory_id,
                                    lot_no, expiry_date, txn_type, qty, ref_type, ref_id, user_id, occurred_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, 'MOVE_OUT', $8, 'INVENTORY_MOVE', NULL, $9, $10),
       ($1, $2, $3, $11, $12, $6, $7, 'MOVE_IN', $13, 'INVENTORY_MOVE', NULL, $9, $10);

-- name: Q13hInventoryPairView :many
SELECT i.inventory_id, i.warehouse_id, i.location_id, l.location_code, i.owner_id,
       i.item_id, it.sku_code, it.item_name, i.lot_no, i.expiry_date, i.status,
       i.on_hand_qty, i.allocated_qty, i.updated_at
FROM inventories i
JOIN locations l ON l.location_id = i.location_id
JOIN items it ON it.item_id = i.item_id
WHERE i.inventory_id IN ($1, $2);

-- name: Q14aInsertOrder :one
INSERT INTO outbound_orders (warehouse_id, owner_id, order_no, requested_ship_date, priority,
                             ship_to_name, ship_to_postal_code, ship_to_prefecture, ship_to_address, ship_to_phone,
                             status, version, created_by, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, 'RECEIVED', 0, $11, $12, $12)
RETURNING outbound_order_id;

-- name: Q14bInsertOrderLines :exec
INSERT INTO outbound_order_lines (outbound_order_id, line_no, item_id, ordered_qty, allocated_qty, shipped_qty)
SELECT $1, u.line_no, u.item_id, u.ordered_qty, 0, 0
FROM unnest($2::int[], $3::bigint[], $4::int[]) AS u(line_no, item_id, ordered_qty);

-- name: Q15aExistingWarehouses :many
SELECT warehouse_id FROM warehouses WHERE warehouse_id = ANY($1::bigint[]);

-- name: Q15bExistingOwners :many
SELECT owner_id FROM owners WHERE owner_id = ANY($1::bigint[]);

-- name: Q15cExistingOrderNos :many
SELECT o.owner_id, o.order_no
FROM outbound_orders o
JOIN unnest($1::bigint[], $2::text[]) AS u(owner_id, order_no)
  ON o.owner_id = u.owner_id AND o.order_no = u.order_no;

-- name: Q18aLockOrder :one
SELECT outbound_order_id, warehouse_id, owner_id, requested_ship_date, status
FROM outbound_orders WHERE outbound_order_id = $1 FOR UPDATE;

-- name: Q18bLockCandidates :many
SELECT i.inventory_id, i.item_id, i.expiry_date, l.location_type, l.location_code,
       i.on_hand_qty, i.allocated_qty
FROM inventories i
JOIN locations l ON l.location_id = i.location_id
WHERE i.warehouse_id = $1 AND i.owner_id = $2 AND i.item_id = ANY($3::bigint[])
  AND i.status = 'AVAILABLE' AND i.on_hand_qty > i.allocated_qty
  AND l.location_type IN ('PICK', 'RESERVE') AND l.is_active
  AND (i.expiry_date IS NULL OR i.expiry_date > $4)
ORDER BY i.inventory_id
FOR UPDATE OF i;

-- name: Q18cAddAllocated :exec
UPDATE inventories SET allocated_qty = allocated_qty + $2, version = version + 1, updated_at = $3
WHERE inventory_id = $1;

-- name: Q18dInsertAllocations :exec
INSERT INTO allocations (outbound_order_line_id, inventory_id, qty, created_at)
SELECT u.line_id, u.inventory_id, u.qty, $4
FROM unnest($1::bigint[], $2::bigint[], $3::int[]) WITH ORDINALITY AS u(line_id, inventory_id, qty, ord)
ORDER BY u.ord;

-- name: Q18eSetLineAllocated :exec
UPDATE outbound_order_lines SET allocated_qty = ordered_qty WHERE outbound_order_line_id = $1;

-- name: Q18fMarkAllocated :exec
UPDATE outbound_orders
SET status = 'ALLOCATED', allocated_at = $2, version = version + 1, updated_at = $2
WHERE outbound_order_id = $1;

-- name: Q19aLockOrder :one
SELECT outbound_order_id, warehouse_id, owner_id, status
FROM outbound_orders WHERE outbound_order_id = $1 FOR UPDATE;

-- name: Q19bAllocations :many
SELECT a.allocation_id, a.inventory_id, a.qty
FROM allocations a
JOIN outbound_order_lines ol ON ol.outbound_order_line_id = a.outbound_order_line_id
WHERE ol.outbound_order_id = $1
ORDER BY a.inventory_id, a.allocation_id;

-- name: Q19cLockInventories :many
SELECT inventory_id, warehouse_id, owner_id, item_id, location_id, lot_no, expiry_date
FROM inventories WHERE inventory_id = ANY($1::bigint[])
ORDER BY inventory_id FOR UPDATE;

-- name: Q19dShipInventory :exec
UPDATE inventories
SET on_hand_qty = on_hand_qty - $2, allocated_qty = allocated_qty - $2,
    version = version + 1, updated_at = $3
WHERE inventory_id = $1;

-- name: Q19eInsertShipTxn :exec
INSERT INTO inventory_transactions (warehouse_id, owner_id, item_id, location_id, inventory_id,
                                    lot_no, expiry_date, txn_type, qty, ref_type, ref_id, user_id, occurred_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, 'SHIP', $8, 'OUTBOUND_ORDER', $9, $10, $11);

-- name: Q19fSetShippedQty :exec
UPDATE outbound_order_lines SET shipped_qty = allocated_qty WHERE outbound_order_id = $1;

-- name: Q19gMarkShipped :exec
UPDATE outbound_orders
SET status = 'SHIPPED', shipped_at = $2, version = version + 1, updated_at = $2
WHERE outbound_order_id = $1;

-- name: Q20aLockOrder :one
SELECT outbound_order_id, warehouse_id, status
FROM outbound_orders WHERE outbound_order_id = $1 FOR UPDATE;

-- name: Q20bLockInventories :many
SELECT inventory_id FROM inventories WHERE inventory_id = ANY($1::bigint[])
ORDER BY inventory_id FOR UPDATE;

-- name: Q20cSubAllocated :exec
UPDATE inventories SET allocated_qty = allocated_qty - $2, version = version + 1, updated_at = $3
WHERE inventory_id = $1;

-- name: Q20dDeleteAllocations :exec
DELETE FROM allocations
WHERE outbound_order_line_id IN (SELECT outbound_order_line_id FROM outbound_order_lines WHERE outbound_order_id = $1);

-- name: Q20eResetLineAllocated :exec
UPDATE outbound_order_lines SET allocated_qty = 0 WHERE outbound_order_id = $1;

-- name: Q20fMarkCancelled :exec
UPDATE outbound_orders
SET status = 'CANCELLED', cancelled_at = $2, version = version + 1, updated_at = $2
WHERE outbound_order_id = $1;
