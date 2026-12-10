-- 計測後の整合性チェック（docs/08「整合性チェック」）。各行の ng が 0 なら合格。
-- 6（k6 の登録件数との一致）は scripts/loadtest.sh が created_orders / created_plans と比べる。
\pset footer off
SELECT '1 on_hand = スナップショット + 計測中の受払' AS check, count(*) AS ng
FROM inventories i
LEFT JOIN verify_inventory_snapshot s USING (inventory_id)
LEFT JOIN (SELECT inventory_id, sum(qty) AS q FROM inventory_transactions
           WHERE txn_id > (SELECT max_txn_id FROM verify_meta) GROUP BY inventory_id) t USING (inventory_id)
WHERE i.on_hand_qty <> coalesce(s.on_hand_qty, 0) + coalesce(t.q, 0)
UNION ALL
SELECT '2 allocated = ALLOCATED の引当の合計', count(*)
FROM inventories i
LEFT JOIN (SELECT a.inventory_id, sum(a.qty) AS q FROM allocations a
           JOIN outbound_order_lines l USING (outbound_order_line_id)
           JOIN outbound_orders o USING (outbound_order_id)
           WHERE o.status = 'ALLOCATED' GROUP BY a.inventory_id) a USING (inventory_id)
WHERE i.allocated_qty <> coalesce(a.q, 0)
UNION ALL
SELECT '3 SHIPPED は shipped = allocated = ordered', count(*)
FROM outbound_order_lines l JOIN outbound_orders o USING (outbound_order_id)
WHERE o.status = 'SHIPPED' AND NOT (l.shipped_qty = l.allocated_qty AND l.allocated_qty = l.ordered_qty)
UNION ALL
SELECT '4 CANCELLED に引当が残っていない', count(*)
FROM allocations a JOIN outbound_order_lines l USING (outbound_order_line_id)
JOIN outbound_orders o USING (outbound_order_id) WHERE o.status = 'CANCELLED'
UNION ALL
SELECT '5 COMPLETED の入荷は received = planned', count(*)
FROM inbound_plan_lines pl JOIN inbound_plans p USING (inbound_plan_id)
WHERE p.status = 'COMPLETED' AND pl.received_qty <> pl.planned_qty;

SELECT (SELECT count(*) FROM outbound_orders WHERE order_no LIKE 'LT%') AS created_orders,
       (SELECT count(*) FROM inbound_plans WHERE plan_no LIKE 'LT%') AS created_plans;
