package io.github.isksss.swms.jdbc;

/**
 * docs/05_標準SQL.md の文。変えてよいのはプレースホルダー（$n → ?）と空白・改行だけ。
 * Go（sqlc）で同じ番号を2回以上使っているところは、JDBC では ? を並べて同じ値を渡す。
 */
final class Sql {

    private Sql() {
    }

    // ---- 参照系

    static final String Q01A = """
            SELECT user_id, password_hash, role, is_active
            FROM users WHERE login_id = ?""";

    static final String Q01B = """
            SELECT warehouse_id FROM user_warehouses
            WHERE user_id = ? ORDER BY warehouse_id""";

    static final String Q02 = "SELECT 1";

    static final String Q04 = """
            SELECT item_id, owner_id, sku_code, item_name, jan_code, category_code, unit_price,
                   weight_g, lot_managed, expiry_managed, status, version, created_at, updated_at
            FROM items WHERE item_id = ?""";

    static final String Q05A = """
            SELECT count(*) FROM items
            WHERE owner_id = ?
              AND (?::text IS NULL OR sku_code LIKE ? || '%' OR item_name LIKE '%' || ? || '%')
              AND (?::text IS NULL OR status = ?)""";

    static final String Q05B = """
            SELECT item_id, owner_id, sku_code, item_name, jan_code, category_code, unit_price,
                   weight_g, lot_managed, expiry_managed, status, version, created_at, updated_at
            FROM items
            WHERE owner_id = ?
              AND (?::text IS NULL OR sku_code LIKE ? || '%' OR item_name LIKE '%' || ? || '%')
              AND (?::text IS NULL OR status = ?)
            ORDER BY sku_code
            LIMIT ? OFFSET ?""";

    static final String Q08A = """
            SELECT count(*)
            FROM inventories i
            JOIN locations l ON l.location_id = i.location_id
            WHERE i.warehouse_id = ?
              AND (?::bigint IS NULL OR i.owner_id = ?)
              AND (?::bigint IS NULL OR i.item_id = ?)
              AND (?::text IS NULL OR l.location_code LIKE ? || '%')
              AND (?::text IS NULL OR i.lot_no = ?)
              AND (?::text IS NULL OR i.status = ?)
              AND (?::date IS NULL OR i.expiry_date < ?)
              AND (?::boolean OR i.on_hand_qty > 0)""";

    static final String Q08B = """
            SELECT i.inventory_id, i.warehouse_id, i.location_id, l.location_code, i.owner_id,
                   i.item_id, it.sku_code, it.item_name, i.lot_no, i.expiry_date, i.status,
                   i.on_hand_qty, i.allocated_qty, i.updated_at
            FROM inventories i
            JOIN locations l ON l.location_id = i.location_id
            JOIN items it ON it.item_id = i.item_id
            WHERE i.warehouse_id = ?
              AND (?::bigint IS NULL OR i.owner_id = ?)
              AND (?::bigint IS NULL OR i.item_id = ?)
              AND (?::text IS NULL OR l.location_code LIKE ? || '%')
              AND (?::text IS NULL OR i.lot_no = ?)
              AND (?::text IS NULL OR i.status = ?)
              AND (?::date IS NULL OR i.expiry_date < ?)
              AND (?::boolean OR i.on_hand_qty > 0)
            ORDER BY l.location_code, i.inventory_id
            LIMIT ? OFFSET ?""";

    static final String Q09A = """
            SELECT count(DISTINCT item_id) FROM inventories
            WHERE warehouse_id = ? AND owner_id = ? AND on_hand_qty > 0""";

    static final String Q09B = """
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
            WHERE i.warehouse_id = ? AND i.owner_id = ? AND i.on_hand_qty > 0
            GROUP BY it.item_id, it.sku_code, it.item_name
            ORDER BY it.sku_code
            LIMIT ? OFFSET ?""";

    static final String Q10A = "SELECT 1 FROM items WHERE item_id = ?";

    static final String Q10B = """
            SELECT count(*) FROM inventory_transactions
            WHERE item_id = ? AND warehouse_id = ? AND occurred_at >= ? AND occurred_at < ?""";

    static final String Q10C = """
            SELECT t.txn_id, t.txn_type, t.qty, l.location_code, t.lot_no, t.expiry_date,
                   t.ref_type, t.ref_id, t.user_id, t.occurred_at
            FROM inventory_transactions t
            JOIN locations l ON l.location_id = t.location_id
            WHERE t.item_id = ? AND t.warehouse_id = ? AND t.occurred_at >= ? AND t.occurred_at < ?
            ORDER BY t.occurred_at DESC, t.txn_id DESC
            LIMIT ? OFFSET ?""";

    static final String Q16A = """
            SELECT outbound_order_id, warehouse_id, owner_id, order_no, requested_ship_date, priority,
                   ship_to_name, ship_to_postal_code, ship_to_prefecture, ship_to_address, ship_to_phone,
                   status, version, allocated_at, shipped_at, cancelled_at, created_at, updated_at
            FROM outbound_orders WHERE outbound_order_id = ?""";

    static final String Q16B = """
            SELECT ol.outbound_order_line_id, ol.line_no, ol.item_id, it.sku_code, it.item_name,
                   ol.ordered_qty, ol.allocated_qty, ol.shipped_qty
            FROM outbound_order_lines ol
            JOIN items it ON it.item_id = ol.item_id
            WHERE ol.outbound_order_id = ?
            ORDER BY ol.line_no""";

    static final String Q16C = """
            SELECT a.outbound_order_line_id, a.allocation_id, a.inventory_id, l.location_code,
                   i.lot_no, i.expiry_date, a.qty
            FROM allocations a
            JOIN outbound_order_lines ol ON ol.outbound_order_line_id = a.outbound_order_line_id
            JOIN inventories i ON i.inventory_id = a.inventory_id
            JOIN locations l ON l.location_id = i.location_id
            WHERE ol.outbound_order_id = ?
            ORDER BY a.allocation_id""";

    static final String Q17A = """
            SELECT count(*) FROM outbound_orders
            WHERE warehouse_id = ?
              AND requested_ship_date BETWEEN ? AND ?
              AND (?::bigint IS NULL OR owner_id = ?)
              AND (?::text IS NULL OR status = ?)
              AND (?::text IS NULL OR order_no LIKE ? || '%')""";

    static final String Q17B = """
            SELECT o.outbound_order_id, o.warehouse_id, o.owner_id, o.order_no, o.requested_ship_date,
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
            LIMIT ? OFFSET ?""";

    // ---- 商品

    static final String Q06A = "SELECT 1 FROM owners WHERE owner_id = ?";

    static final String Q06B = """
            INSERT INTO items (owner_id, sku_code, item_name, jan_code, category_code, unit_price,
                               weight_g, lot_managed, expiry_managed, status, version, created_at, updated_at)
            VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 'ACTIVE', 0, ?, ?)
            RETURNING item_id, owner_id, sku_code, item_name, jan_code, category_code, unit_price,
                      weight_g, lot_managed, expiry_managed, status, version, created_at, updated_at""";

    static final String Q07A = """
            UPDATE items
            SET item_name = ?, jan_code = ?, category_code = ?, unit_price = ?, weight_g = ?,
                status = ?, version = version + 1, updated_at = ?
            WHERE item_id = ? AND version = ?
            RETURNING item_id, owner_id, sku_code, item_name, jan_code, category_code, unit_price,
                      weight_g, lot_managed, expiry_managed, status, version, created_at, updated_at""";

    // ---- 参照チェック

    static final String R01 = "SELECT 1 FROM warehouses WHERE warehouse_id = ?";

    static final String R03 = """
            SELECT item_id, owner_id, lot_managed, expiry_managed, status
            FROM items WHERE item_id = ANY(?::bigint[])""";

    // ---- 入荷

    static final String Q11A = """
            INSERT INTO inbound_plans (warehouse_id, owner_id, plan_no, supplier_name, planned_date,
                                       status, version, created_by, created_at, updated_at)
            VALUES (?, ?, ?, ?, ?, 'PLANNED', 0, ?, ?, ?)
            RETURNING inbound_plan_id""";

    static final String Q11B = """
            INSERT INTO inbound_plan_lines (inbound_plan_id, line_no, item_id, lot_no, expiry_date, planned_qty, received_qty)
            SELECT ?, u.line_no, u.item_id, u.lot_no, u.expiry_date, u.planned_qty, 0
            FROM unnest(?::int[], ?::bigint[], ?::text[], ?::date[], ?::int[])
                 AS u(line_no, item_id, lot_no, expiry_date, planned_qty)""";

    static final String Q11C = """
            SELECT inbound_plan_id, warehouse_id, owner_id, plan_no, supplier_name, planned_date,
                   status, version, created_at, updated_at
            FROM inbound_plans WHERE inbound_plan_id = ?""";

    static final String Q11D = """
            SELECT pl.inbound_plan_line_id, pl.line_no, pl.item_id, it.sku_code, pl.lot_no,
                   pl.expiry_date, pl.planned_qty, pl.received_qty
            FROM inbound_plan_lines pl
            JOIN items it ON it.item_id = pl.item_id
            WHERE pl.inbound_plan_id = ?
            ORDER BY pl.line_no""";

    static final String Q12A = """
            SELECT inbound_plan_id, warehouse_id, owner_id, status
            FROM inbound_plans WHERE inbound_plan_id = ? FOR UPDATE""";

    static final String Q12B = """
            SELECT inbound_plan_line_id, line_no, item_id, lot_no, expiry_date, planned_qty, received_qty
            FROM inbound_plan_lines WHERE inbound_plan_id = ?""";

    static final String Q12C = """
            SELECT location_id, location_code, is_active
            FROM locations WHERE warehouse_id = ? AND location_code = ANY(?::text[])""";

    static final String Q12D = """
            INSERT INTO inventories (warehouse_id, location_id, owner_id, item_id, lot_no, expiry_date,
                                     status, on_hand_qty, allocated_qty, version, created_at, updated_at)
            VALUES (?, ?, ?, ?, ?, ?, 'AVAILABLE', ?, 0, 0, ?, ?)
            ON CONFLICT ON CONSTRAINT uq_inventories_key
            DO UPDATE SET on_hand_qty = inventories.on_hand_qty + EXCLUDED.on_hand_qty,
                          version = inventories.version + 1,
                          updated_at = EXCLUDED.updated_at
            RETURNING inventory_id""";

    static final String Q12E = """
            INSERT INTO inventory_transactions (warehouse_id, owner_id, item_id, location_id, inventory_id,
                                                lot_no, expiry_date, txn_type, qty, ref_type, ref_id, user_id, occurred_at)
            VALUES (?, ?, ?, ?, ?, ?, ?, 'RECEIVE', ?, 'INBOUND_PLAN', ?, ?, ?)""";

    static final String Q12F = """
            UPDATE inbound_plan_lines SET received_qty = received_qty + ?
            WHERE inbound_plan_line_id = ?""";

    static final String Q12G = """
            UPDATE inbound_plans SET status = ?, version = version + 1, updated_at = ?
            WHERE inbound_plan_id = ?""";

    // ---- 移動

    static final String Q13A = """
            SELECT inventory_id, warehouse_id, location_id, owner_id, item_id, lot_no, expiry_date, status
            FROM inventories WHERE inventory_id = ?""";

    static final String Q13B = "SELECT location_id, is_active FROM locations WHERE warehouse_id = ? AND location_code = ?";

    static final String Q13C = """
            INSERT INTO inventories (warehouse_id, location_id, owner_id, item_id, lot_no, expiry_date,
                                     status, on_hand_qty, allocated_qty, version, created_at, updated_at)
            VALUES (?, ?, ?, ?, ?, ?, ?, 0, 0, 0, ?, ?)
            ON CONFLICT ON CONSTRAINT uq_inventories_key DO NOTHING
            RETURNING inventory_id""";

    static final String Q13D = """
            SELECT inventory_id FROM inventories
            WHERE location_id = ? AND owner_id = ? AND item_id = ? AND lot_no = ?
              AND expiry_date IS NOT DISTINCT FROM ? AND status = ?""";

    static final String Q13E = """
            SELECT inventory_id, on_hand_qty, allocated_qty
            FROM inventories WHERE inventory_id IN (?, ?)
            ORDER BY inventory_id FOR UPDATE""";

    static final String Q13F = """
            UPDATE inventories SET on_hand_qty = on_hand_qty + ?, version = version + 1, updated_at = ?
            WHERE inventory_id = ?""";

    static final String Q13G = """
            INSERT INTO inventory_transactions (warehouse_id, owner_id, item_id, location_id, inventory_id,
                                                lot_no, expiry_date, txn_type, qty, ref_type, ref_id, user_id, occurred_at)
            VALUES (?, ?, ?, ?, ?, ?, ?, 'MOVE_OUT', ?, 'INVENTORY_MOVE', NULL, ?, ?),
                   (?, ?, ?, ?, ?, ?, ?, 'MOVE_IN', ?, 'INVENTORY_MOVE', NULL, ?, ?)""";

    static final String Q13H = """
            SELECT i.inventory_id, i.warehouse_id, i.location_id, l.location_code, i.owner_id,
                   i.item_id, it.sku_code, it.item_name, i.lot_no, i.expiry_date, i.status,
                   i.on_hand_qty, i.allocated_qty, i.updated_at
            FROM inventories i
            JOIN locations l ON l.location_id = i.location_id
            JOIN items it ON it.item_id = i.item_id
            WHERE i.inventory_id IN (?, ?)""";

    // ---- 出荷

    static final String Q14A = """
            INSERT INTO outbound_orders (warehouse_id, owner_id, order_no, requested_ship_date, priority,
                                         ship_to_name, ship_to_postal_code, ship_to_prefecture, ship_to_address, ship_to_phone,
                                         status, version, created_by, created_at, updated_at)
            VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'RECEIVED', 0, ?, ?, ?)
            RETURNING outbound_order_id""";

    static final String Q14B = """
            INSERT INTO outbound_order_lines (outbound_order_id, line_no, item_id, ordered_qty, allocated_qty, shipped_qty)
            SELECT ?, u.line_no, u.item_id, u.ordered_qty, 0, 0
            FROM unnest(?::int[], ?::bigint[], ?::int[]) AS u(line_no, item_id, ordered_qty)""";

    static final String Q15A = "SELECT warehouse_id FROM warehouses WHERE warehouse_id = ANY(?::bigint[])";

    static final String Q15B = "SELECT owner_id FROM owners WHERE owner_id = ANY(?::bigint[])";

    static final String Q15C = """
            SELECT o.owner_id, o.order_no
            FROM outbound_orders o
            JOIN unnest(?::bigint[], ?::text[]) AS u(owner_id, order_no)
              ON o.owner_id = u.owner_id AND o.order_no = u.order_no""";

    static final String Q18A = """
            SELECT outbound_order_id, warehouse_id, owner_id, requested_ship_date, status
            FROM outbound_orders WHERE outbound_order_id = ? FOR UPDATE""";

    static final String Q18B = """
            SELECT i.inventory_id, i.item_id, i.expiry_date, l.location_type, l.location_code,
                   i.on_hand_qty, i.allocated_qty
            FROM inventories i
            JOIN locations l ON l.location_id = i.location_id
            WHERE i.warehouse_id = ? AND i.owner_id = ? AND i.item_id = ANY(?::bigint[])
              AND i.status = 'AVAILABLE' AND i.on_hand_qty > i.allocated_qty
              AND l.location_type IN ('PICK', 'RESERVE') AND l.is_active
              AND (i.expiry_date IS NULL OR i.expiry_date > ?)
            ORDER BY i.inventory_id
            FOR UPDATE OF i""";

    static final String Q18C = """
            UPDATE inventories SET allocated_qty = allocated_qty + ?, version = version + 1, updated_at = ?
            WHERE inventory_id = ?""";

    static final String Q18D = """
            INSERT INTO allocations (outbound_order_line_id, inventory_id, qty, created_at)
            SELECT u.line_id, u.inventory_id, u.qty, ?
            FROM unnest(?::bigint[], ?::bigint[], ?::int[]) WITH ORDINALITY AS u(line_id, inventory_id, qty, ord)
            ORDER BY u.ord""";

    static final String Q18E = "UPDATE outbound_order_lines SET allocated_qty = ordered_qty WHERE outbound_order_line_id = ?";

    static final String Q18F = """
            UPDATE outbound_orders
            SET status = 'ALLOCATED', allocated_at = ?, version = version + 1, updated_at = ?
            WHERE outbound_order_id = ?""";

    static final String Q19A = """
            SELECT outbound_order_id, warehouse_id, owner_id, status
            FROM outbound_orders WHERE outbound_order_id = ? FOR UPDATE""";

    static final String Q19B = """
            SELECT a.allocation_id, a.inventory_id, a.qty
            FROM allocations a
            JOIN outbound_order_lines ol ON ol.outbound_order_line_id = a.outbound_order_line_id
            WHERE ol.outbound_order_id = ?
            ORDER BY a.inventory_id, a.allocation_id""";

    static final String Q19C = """
            SELECT inventory_id, warehouse_id, owner_id, item_id, location_id, lot_no, expiry_date
            FROM inventories WHERE inventory_id = ANY(?::bigint[])
            ORDER BY inventory_id FOR UPDATE""";

    static final String Q19D = """
            UPDATE inventories
            SET on_hand_qty = on_hand_qty - ?, allocated_qty = allocated_qty - ?,
                version = version + 1, updated_at = ?
            WHERE inventory_id = ?""";

    static final String Q19E = """
            INSERT INTO inventory_transactions (warehouse_id, owner_id, item_id, location_id, inventory_id,
                                                lot_no, expiry_date, txn_type, qty, ref_type, ref_id, user_id, occurred_at)
            VALUES (?, ?, ?, ?, ?, ?, ?, 'SHIP', ?, 'OUTBOUND_ORDER', ?, ?, ?)""";

    static final String Q19F = "UPDATE outbound_order_lines SET shipped_qty = allocated_qty WHERE outbound_order_id = ?";

    static final String Q19G = """
            UPDATE outbound_orders
            SET status = 'SHIPPED', shipped_at = ?, version = version + 1, updated_at = ?
            WHERE outbound_order_id = ?""";

    static final String Q20A = """
            SELECT outbound_order_id, warehouse_id, status
            FROM outbound_orders WHERE outbound_order_id = ? FOR UPDATE""";

    static final String Q20B = """
            SELECT inventory_id FROM inventories WHERE inventory_id = ANY(?::bigint[])
            ORDER BY inventory_id FOR UPDATE""";

    static final String Q20C = """
            UPDATE inventories SET allocated_qty = allocated_qty - ?, version = version + 1, updated_at = ?
            WHERE inventory_id = ?""";

    static final String Q20D = """
            DELETE FROM allocations
            WHERE outbound_order_line_id IN (SELECT outbound_order_line_id FROM outbound_order_lines WHERE outbound_order_id = ?)""";

    static final String Q20E = "UPDATE outbound_order_lines SET allocated_qty = 0 WHERE outbound_order_id = ?";

    static final String Q20F = """
            UPDATE outbound_orders
            SET status = 'CANCELLED', cancelled_at = ?, version = version + 1, updated_at = ?
            WHERE outbound_order_id = ?""";
}
