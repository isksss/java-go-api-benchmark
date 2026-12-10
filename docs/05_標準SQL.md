---
created: "2026-12-10"
tags:
  - spec
---
# 05_標準SQL

[在庫管理API性能比較](README.md) の仕様書。**SQL共通版**（[06_実装バリエーションと実装ルール](06_実装バリエーションと実装ルール.md)）が発行するSQLを固定する。

- SQL共通版は、各APIでここに書いた文を、書いた順番に、書いた回数だけ発行する（文の追加・統合・省略は禁止）
- プレースホルダーの書き方（`$1` / `?` / `:name`）と空白・改行は変えてよい。それ以外の文面は変えない
- ORM版はこのSQLに従わなくてよい（ただしロック順と結果は [04_API詳細仕様](04_API詳細仕様.md) と同じにする）
- `BEGIN` / `COMMIT` / `ROLLBACK` はドライバの通常のトランザクション機能で発行する

## 参照系

### Q01 ログイン（A01）

```sql
-- Q01a
SELECT user_id, password_hash, role, is_active
FROM users WHERE login_id = $1;

-- Q01b（ユーザーがいて有効なときだけ）
SELECT warehouse_id FROM user_warehouses
WHERE user_id = $1 ORDER BY warehouse_id;
```

### Q02 DBヘルスチェック（A03）

```sql
SELECT 1;
```

### Q04 商品詳細（A04）

```sql
SELECT item_id, owner_id, sku_code, item_name, jan_code, category_code, unit_price,
       weight_g, lot_managed, expiry_managed, status, version, created_at, updated_at
FROM items WHERE item_id = $1;
```

### Q05 商品検索（A05）

`$2` は検索語をエスケープ済みの値（`\` → `\\`、`%` → `\%`、`_` → `\_`）。無ければ NULL。

```sql
-- Q05a 件数
SELECT count(*) FROM items
WHERE owner_id = $1
  AND ($2::text IS NULL OR sku_code LIKE $2 || '%' OR item_name LIKE '%' || $2 || '%')
  AND ($3::text IS NULL OR status = $3);

-- Q05b 明細
SELECT item_id, owner_id, sku_code, item_name, jan_code, category_code, unit_price,
       weight_g, lot_managed, expiry_managed, status, version, created_at, updated_at
FROM items
WHERE owner_id = $1
  AND ($2::text IS NULL OR sku_code LIKE $2 || '%' OR item_name LIKE '%' || $2 || '%')
  AND ($3::text IS NULL OR status = $3)
ORDER BY sku_code
LIMIT $4 OFFSET $5;
```

### Q08 在庫照会（A08）

```sql
-- Q08a 件数
SELECT count(*)
FROM inventories i
JOIN locations l ON l.location_id = i.location_id
WHERE i.warehouse_id = $1
  AND ($2::bigint IS NULL OR i.owner_id = $2)
  AND ($3::bigint IS NULL OR i.item_id = $3)
  AND ($4::text IS NULL OR l.location_code LIKE $4 || '%')
  AND ($5::text IS NULL OR i.lot_no = $5)
  AND ($6::text IS NULL OR i.status = $6)
  AND ($7::date IS NULL OR i.expiry_date < $7)
  AND ($8::boolean OR i.on_hand_qty > 0);

-- Q08b 明細
SELECT i.inventory_id, i.warehouse_id, i.location_id, l.location_code, i.owner_id,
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
LIMIT $9 OFFSET $10;
```

`$4` もエスケープ済みの値を渡す。

### Q09 在庫サマリ（A09）

```sql
-- Q09a 件数
SELECT count(DISTINCT item_id) FROM inventories
WHERE warehouse_id = $1 AND owner_id = $2 AND on_hand_qty > 0;

-- Q09b 明細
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
```

`sum` の結果は `bigint` で返るが、APIでは整数として出す。

### Q10 受払履歴（A10）

`$3`・`$4` は JST の日付から計算した UTC の時刻（`from 00:00 JST`、`to の翌日 00:00 JST`）。

```sql
-- Q10a 商品の存在確認
SELECT 1 FROM items WHERE item_id = $1;

-- Q10b 件数
SELECT count(*) FROM inventory_transactions
WHERE item_id = $1 AND warehouse_id = $2 AND occurred_at >= $3 AND occurred_at < $4;

-- Q10c 明細
SELECT t.txn_id, t.txn_type, t.qty, l.location_code, t.lot_no, t.expiry_date,
       t.ref_type, t.ref_id, t.user_id, t.occurred_at
FROM inventory_transactions t
JOIN locations l ON l.location_id = t.location_id
WHERE t.item_id = $1 AND t.warehouse_id = $2 AND t.occurred_at >= $3 AND t.occurred_at < $4
ORDER BY t.occurred_at DESC, t.txn_id DESC
LIMIT $5 OFFSET $6;
```

### Q16 出荷指示詳細（A16）・更新系のレスポンス組み立て

A14・A18〜A20 のレスポンスも、更新後に同じトランザクション内でこの3文を発行して組み立てる。

```sql
-- Q16a 見出し
SELECT outbound_order_id, warehouse_id, owner_id, order_no, requested_ship_date, priority,
       ship_to_name, ship_to_postal_code, ship_to_prefecture, ship_to_address, ship_to_phone,
       status, version, allocated_at, shipped_at, cancelled_at, created_at, updated_at
FROM outbound_orders WHERE outbound_order_id = $1;

-- Q16b 明細
SELECT ol.outbound_order_line_id, ol.line_no, ol.item_id, it.sku_code, it.item_name,
       ol.ordered_qty, ol.allocated_qty, ol.shipped_qty
FROM outbound_order_lines ol
JOIN items it ON it.item_id = ol.item_id
WHERE ol.outbound_order_id = $1
ORDER BY ol.line_no;

-- Q16c 引当
SELECT a.outbound_order_line_id, a.allocation_id, a.inventory_id, l.location_code,
       i.lot_no, i.expiry_date, a.qty
FROM allocations a
JOIN outbound_order_lines ol ON ol.outbound_order_line_id = a.outbound_order_line_id
JOIN inventories i ON i.inventory_id = a.inventory_id
JOIN locations l ON l.location_id = i.location_id
WHERE ol.outbound_order_id = $1
ORDER BY a.allocation_id;
```

A16 では Q16a の後に倉庫スコープを判定し、権限が無ければ Q16b・Q16c は発行しない。

### Q17 出荷指示検索（A17）

```sql
-- Q17a 件数
SELECT count(*) FROM outbound_orders
WHERE warehouse_id = $1
  AND requested_ship_date BETWEEN $2 AND $3
  AND ($4::bigint IS NULL OR owner_id = $4)
  AND ($5::text IS NULL OR status = $5)
  AND ($6::text IS NULL OR order_no LIKE $6 || '%');

-- Q17b 明細
SELECT o.outbound_order_id, o.warehouse_id, o.owner_id, o.order_no, o.requested_ship_date,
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
LIMIT $7 OFFSET $8;
```

## 更新系

### Q06 商品登録（A06）

```sql
-- Q06a 荷主の存在確認
SELECT 1 FROM owners WHERE owner_id = $1;

-- Q06b 登録（一意制約違反 23505 → 409 DUPLICATE）
INSERT INTO items (owner_id, sku_code, item_name, jan_code, category_code, unit_price,
                   weight_g, lot_managed, expiry_managed, status, version, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, 'ACTIVE', 0, $10, $10)
RETURNING item_id, owner_id, sku_code, item_name, jan_code, category_code, unit_price,
          weight_g, lot_managed, expiry_managed, status, version, created_at, updated_at;
```

トランザクションは張らない（自動コミット）。

### Q07 商品更新（A07）

```sql
-- Q07a 更新
UPDATE items
SET item_name = $2, jan_code = $3, category_code = $4, unit_price = $5, weight_g = $6,
    status = $7, version = version + 1, updated_at = $9
WHERE item_id = $1 AND version = $8
RETURNING item_id, owner_id, sku_code, item_name, jan_code, category_code, unit_price,
          weight_g, lot_managed, expiry_managed, status, version, created_at, updated_at;

-- Q07b（0件更新のときだけ）存在確認
SELECT 1 FROM items WHERE item_id = $1;
```

トランザクションは張らない（自動コミット）。

### 共通: 参照チェック

```sql
-- R01 倉庫
SELECT 1 FROM warehouses WHERE warehouse_id = $1;
-- R02 荷主
SELECT 1 FROM owners WHERE owner_id = $1;
-- R03 商品（一括）
SELECT item_id, owner_id, lot_managed, expiry_managed, status
FROM items WHERE item_id = ANY($1::bigint[]);
```

### Q11 入荷予定登録（A11）

```text
BEGIN
R01 → R02 → R03
Q11a → Q11b
（レスポンスは Q11c・Q11d で組み立て）
COMMIT
```

```sql
-- Q11a 見出し（23505 → 409 DUPLICATE）
INSERT INTO inbound_plans (warehouse_id, owner_id, plan_no, supplier_name, planned_date,
                           status, version, created_by, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, 'PLANNED', 0, $6, $7, $7)
RETURNING inbound_plan_id;

-- Q11b 明細（1文でまとめて登録。配列は lineNo のリクエスト順）
INSERT INTO inbound_plan_lines (inbound_plan_id, line_no, item_id, lot_no, expiry_date, planned_qty, received_qty)
SELECT $1, u.line_no, u.item_id, u.lot_no, u.expiry_date, u.planned_qty, 0
FROM unnest($2::int[], $3::bigint[], $4::text[], $5::date[], $6::int[])
     AS u(line_no, item_id, lot_no, expiry_date, planned_qty);

-- Q11c 見出し取得
SELECT inbound_plan_id, warehouse_id, owner_id, plan_no, supplier_name, planned_date,
       status, version, created_at, updated_at
FROM inbound_plans WHERE inbound_plan_id = $1;

-- Q11d 明細取得
SELECT pl.inbound_plan_line_id, pl.line_no, pl.item_id, it.sku_code, pl.lot_no,
       pl.expiry_date, pl.planned_qty, pl.received_qty
FROM inbound_plan_lines pl
JOIN items it ON it.item_id = pl.item_id
WHERE pl.inbound_plan_id = $1
ORDER BY pl.line_no;
```

`lot_no` が無い明細は `''` を渡す。

### Q12 入荷実績登録（A12）

```text
BEGIN
Q12a → Q11d相当の明細取得(Q12b) → Q12c
明細ごとに（並び順は 04 のとおり）: Q12d → Q12e → Q12f
Q12g
Q11c → Q11d
COMMIT
```

```sql
-- Q12a 見出しをロック
SELECT inbound_plan_id, warehouse_id, owner_id, status
FROM inbound_plans WHERE inbound_plan_id = $1 FOR UPDATE;

-- Q12b 明細
SELECT inbound_plan_line_id, line_no, item_id, lot_no, expiry_date, planned_qty, received_qty
FROM inbound_plan_lines WHERE inbound_plan_id = $1;

-- Q12c ロケーション（一括）
SELECT location_id, location_code, is_active
FROM locations WHERE warehouse_id = $1 AND location_code = ANY($2::text[]);

-- Q12d 在庫を加算（無ければ作成）
INSERT INTO inventories (warehouse_id, location_id, owner_id, item_id, lot_no, expiry_date,
                         status, on_hand_qty, allocated_qty, version, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, 'AVAILABLE', $7, 0, 0, $8, $8)
ON CONFLICT ON CONSTRAINT uq_inventories_key
DO UPDATE SET on_hand_qty = inventories.on_hand_qty + EXCLUDED.on_hand_qty,
              version = inventories.version + 1,
              updated_at = EXCLUDED.updated_at
RETURNING inventory_id;

-- Q12e 受払履歴
INSERT INTO inventory_transactions (warehouse_id, owner_id, item_id, location_id, inventory_id,
                                    lot_no, expiry_date, txn_type, qty, ref_type, ref_id, user_id, occurred_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, 'RECEIVE', $8, 'INBOUND_PLAN', $9, $10, $11);

-- Q12f 明細
UPDATE inbound_plan_lines SET received_qty = received_qty + $2
WHERE inbound_plan_line_id = $1;

-- Q12g 見出し（$2 は 'RECEIVING' または 'COMPLETED'。アプリで判定）
UPDATE inbound_plans SET status = $2, version = version + 1, updated_at = $3
WHERE inbound_plan_id = $1;
```

### Q13 ロケーション移動（A13）

```text
BEGIN
Q13a → Q13b → Q13c →（Q13c が0件なら Q13d）→ Q13e
Q13f（移動元）→ Q13f（移動先）※ inventory_id の昇順
Q13g
Q13h
COMMIT
```

```sql
-- Q13a 移動元（ロックなし）
SELECT inventory_id, warehouse_id, location_id, owner_id, item_id, lot_no, expiry_date, status
FROM inventories WHERE inventory_id = $1;

-- Q13b 移動先ロケーション
SELECT location_id, is_active FROM locations WHERE warehouse_id = $1 AND location_code = $2;

-- Q13c 移動先の在庫行を作成（あれば何もしない）
INSERT INTO inventories (warehouse_id, location_id, owner_id, item_id, lot_no, expiry_date,
                         status, on_hand_qty, allocated_qty, version, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, 0, 0, 0, $8, $8)
ON CONFLICT ON CONSTRAINT uq_inventories_key DO NOTHING
RETURNING inventory_id;

-- Q13d 移動先の在庫行のID（Q13c で返らなかったとき）
SELECT inventory_id FROM inventories
WHERE location_id = $1 AND owner_id = $2 AND item_id = $3 AND lot_no = $4
  AND expiry_date IS NOT DISTINCT FROM $5 AND status = $6;

-- Q13e 2行を inventory_id の昇順でロック
SELECT inventory_id, on_hand_qty, allocated_qty
FROM inventories WHERE inventory_id IN ($1, $2)
ORDER BY inventory_id FOR UPDATE;

-- Q13f 数量更新（移動元は -qty、移動先は +qty）
UPDATE inventories SET on_hand_qty = on_hand_qty + $2, version = version + 1, updated_at = $3
WHERE inventory_id = $1;

-- Q13g 受払履歴（2行）
INSERT INTO inventory_transactions (warehouse_id, owner_id, item_id, location_id, inventory_id,
                                    lot_no, expiry_date, txn_type, qty, ref_type, ref_id, user_id, occurred_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, 'MOVE_OUT', $8, 'INVENTORY_MOVE', NULL, $9, $10),
       ($1, $2, $3, $11, $12, $6, $7, 'MOVE_IN', $13, 'INVENTORY_MOVE', NULL, $9, $10);

-- Q13h レスポンス用（2行）
SELECT i.inventory_id, i.warehouse_id, i.location_id, l.location_code, i.owner_id,
       i.item_id, it.sku_code, it.item_name, i.lot_no, i.expiry_date, i.status,
       i.on_hand_qty, i.allocated_qty, i.updated_at
FROM inventories i
JOIN locations l ON l.location_id = i.location_id
JOIN items it ON it.item_id = i.item_id
WHERE i.inventory_id IN ($1, $2);
```

### Q14 出荷指示登録（A14）

```text
BEGIN
R01 → R02 → R03
Q14a → Q14b
Q16a → Q16b → Q16c
COMMIT
```

```sql
-- Q14a 見出し（23505 → 409 DUPLICATE）
INSERT INTO outbound_orders (warehouse_id, owner_id, order_no, requested_ship_date, priority,
                             ship_to_name, ship_to_postal_code, ship_to_prefecture, ship_to_address, ship_to_phone,
                             status, version, created_by, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, 'RECEIVED', 0, $11, $12, $12)
RETURNING outbound_order_id;

-- Q14b 明細
INSERT INTO outbound_order_lines (outbound_order_id, line_no, item_id, ordered_qty, allocated_qty, shipped_qty)
SELECT $1, u.line_no, u.item_id, u.ordered_qty, 0, 0
FROM unnest($2::int[], $3::bigint[], $4::int[]) AS u(line_no, item_id, ordered_qty);
```

### Q15 出荷指示一括登録（A15）

```text
BEGIN
Q15a（全要素の warehouseId を重複除去して一括）
Q15b（全要素の ownerId を重複除去して一括）
R03（全要素の itemId を重複除去して一括）
Q15c（DB上の orderNo 重複を一括確認）
要素ごとに（リクエスト順）: Q14a → Q14b
COMMIT
```

```sql
-- Q15a
SELECT warehouse_id FROM warehouses WHERE warehouse_id = ANY($1::bigint[]);
-- Q15b
SELECT owner_id FROM owners WHERE owner_id = ANY($1::bigint[]);
-- Q15c（$1 と $2 は同じ長さの配列）
SELECT o.owner_id, o.order_no
FROM outbound_orders o
JOIN unnest($1::bigint[], $2::text[]) AS u(owner_id, order_no)
  ON o.owner_id = u.owner_id AND o.order_no = u.order_no;
```

- Q15c で重複が見つかったら、その時点でロールバックして `409 DUPLICATE`
- 同時実行で Q14a が `23505` になった場合も `409 DUPLICATE`（`details` はその1要素のみでよい）
- ドライバのバッチ・パイプライン機能は使わず、1文ずつ発行する

### Q18 引当（A18）

```text
BEGIN
Q18a → Q16b → Q18b
（不足なら ROLLBACK して 409）
Q18c（在庫ごと、inventory_id の昇順）
Q18d（1文）
Q18e（明細ごと、lineNo の昇順）
Q18f
Q16a → Q16b → Q16c
COMMIT
```

```sql
-- Q18a 見出しをロック
SELECT outbound_order_id, warehouse_id, owner_id, requested_ship_date, status
FROM outbound_orders WHERE outbound_order_id = $1 FOR UPDATE;

-- Q18b 候補在庫をロック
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

-- Q18c 在庫の引当数を加算
UPDATE inventories SET allocated_qty = allocated_qty + $2, version = version + 1, updated_at = $3
WHERE inventory_id = $1;

-- Q18d 引当を登録（配列は 04 の採番順）
INSERT INTO allocations (outbound_order_line_id, inventory_id, qty, created_at)
SELECT u.line_id, u.inventory_id, u.qty, $4
FROM unnest($1::bigint[], $2::bigint[], $3::int[]) WITH ORDINALITY AS u(line_id, inventory_id, qty, ord)
ORDER BY u.ord;

-- Q18e 明細
UPDATE outbound_order_lines SET allocated_qty = ordered_qty WHERE outbound_order_line_id = $1;

-- Q18f 見出し
UPDATE outbound_orders
SET status = 'ALLOCATED', allocated_at = $2, version = version + 1, updated_at = $2
WHERE outbound_order_id = $1;
```

### Q19 出荷確定（A19）

```text
BEGIN
Q19a → Q19b → Q19c
引当ごと（inventory_id 昇順、allocation_id 昇順）: Q19d → Q19e
Q19f → Q19g
Q16a → Q16b → Q16c
COMMIT
```

```sql
-- Q19a 見出しをロック
SELECT outbound_order_id, warehouse_id, owner_id, status
FROM outbound_orders WHERE outbound_order_id = $1 FOR UPDATE;

-- Q19b 引当
SELECT a.allocation_id, a.inventory_id, a.qty
FROM allocations a
JOIN outbound_order_lines ol ON ol.outbound_order_line_id = a.outbound_order_line_id
WHERE ol.outbound_order_id = $1
ORDER BY a.inventory_id, a.allocation_id;

-- Q19c 在庫をロック
SELECT inventory_id, warehouse_id, owner_id, item_id, location_id, lot_no, expiry_date
FROM inventories WHERE inventory_id = ANY($1::bigint[])
ORDER BY inventory_id FOR UPDATE;

-- Q19d 在庫を減算
UPDATE inventories
SET on_hand_qty = on_hand_qty - $2, allocated_qty = allocated_qty - $2,
    version = version + 1, updated_at = $3
WHERE inventory_id = $1;

-- Q19e 受払履歴
INSERT INTO inventory_transactions (warehouse_id, owner_id, item_id, location_id, inventory_id,
                                    lot_no, expiry_date, txn_type, qty, ref_type, ref_id, user_id, occurred_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, 'SHIP', $8, 'OUTBOUND_ORDER', $9, $10, $11);

-- Q19f 明細
UPDATE outbound_order_lines SET shipped_qty = allocated_qty WHERE outbound_order_id = $1;

-- Q19g 見出し
UPDATE outbound_orders
SET status = 'SHIPPED', shipped_at = $2, version = version + 1, updated_at = $2
WHERE outbound_order_id = $1;
```

### Q20 出荷指示取消（A20）

```text
BEGIN
Q20a
（ALLOCATED のとき）Q19b → Q20b → 引当ごと Q20c → Q20d → Q20e
Q20f
Q16a → Q16b → Q16c
COMMIT
```

```sql
-- Q20a 見出しをロック
SELECT outbound_order_id, warehouse_id, status
FROM outbound_orders WHERE outbound_order_id = $1 FOR UPDATE;

-- Q20b 在庫をロック
SELECT inventory_id FROM inventories WHERE inventory_id = ANY($1::bigint[])
ORDER BY inventory_id FOR UPDATE;

-- Q20c 引当数を減算
UPDATE inventories SET allocated_qty = allocated_qty - $2, version = version + 1, updated_at = $3
WHERE inventory_id = $1;

-- Q20d 引当を削除
DELETE FROM allocations
WHERE outbound_order_line_id IN (SELECT outbound_order_line_id FROM outbound_order_lines WHERE outbound_order_id = $1);

-- Q20e 明細
UPDATE outbound_order_lines SET allocated_qty = 0 WHERE outbound_order_id = $1;

-- Q20f 見出し
UPDATE outbound_orders
SET status = 'CANCELLED', cancelled_at = $2, version = version + 1, updated_at = $2
WHERE outbound_order_id = $1;
```

## 未決事項

- なし

## 関連

- [02_データモデル](02_データモデル.md)
- [04_API詳細仕様](04_API詳細仕様.md)
