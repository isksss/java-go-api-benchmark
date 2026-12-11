-- 契約テスト用の小規模データ（docs/07_テストデータ仕様.md の small）
-- 何度流しても同じ状態になる。パスワードは全員 "password"。
BEGIN;

TRUNCATE warehouses, owners, zones, locations, users, user_warehouses, items,
         inventories, inventory_transactions, inbound_plans, inbound_plan_lines,
         outbound_orders, outbound_order_lines, allocations
  RESTART IDENTITY CASCADE;

-- 時刻はマイクロ秒まで入れて、APIでミリ秒に切り捨てられることを確かめる
-- =========================================================
-- マスタ
-- =========================================================
INSERT INTO warehouses (warehouse_id, warehouse_code, warehouse_name, created_at, updated_at) OVERRIDING SYSTEM VALUE VALUES
  (1, 'WH01', '東京第一倉庫', '2026-11-01T00:00:00.123456Z', '2026-11-01T00:00:00.123456Z'),
  (2, 'WH02', '大阪第一倉庫', '2026-11-01T00:00:00.123456Z', '2026-11-01T00:00:00.123456Z'),
  (3, 'WH03', '福岡第一倉庫', '2026-11-01T00:00:00.123456Z', '2026-11-01T00:00:00.123456Z');

INSERT INTO owners (owner_id, owner_code, owner_name, created_at, updated_at) OVERRIDING SYSTEM VALUE VALUES
  (1, 'OWN001', '東日本食品株式会社', '2026-11-01T00:00:00.123456Z', '2026-11-01T00:00:00.123456Z'),
  (2, 'OWN002', '西日本日用品株式会社', '2026-11-01T00:00:00.123456Z', '2026-11-01T00:00:00.123456Z'),
  (3, 'OWN003', '九州物産株式会社', '2026-11-01T00:00:00.123456Z', '2026-11-01T00:00:00.123456Z');

INSERT INTO zones (zone_id, warehouse_id, zone_code, zone_type) OVERRIDING SYSTEM VALUE VALUES
  (1, 1, 'A', 'AMBIENT'),
  (2, 1, 'B', 'CHILLED'),
  (3, 2, 'A', 'AMBIENT'),
  (4, 3, 'A', 'AMBIENT');

-- location_type: 段01〜02 = PICK、03〜05 = RESERVE、A-25 = INBOUND、B-25 = OUTBOUND
INSERT INTO locations (location_id, warehouse_id, zone_id, location_code, location_type, is_active) OVERRIDING SYSTEM VALUE VALUES
  ( 1, 1, 1, 'A-01-01-01', 'PICK',     true),
  ( 2, 1, 1, 'A-01-01-02', 'PICK',     true),
  ( 3, 1, 1, 'A-01-01-03', 'RESERVE',  true),
  ( 4, 1, 1, 'A-01-02-01', 'PICK',     true),
  ( 5, 1, 1, 'A-01-02-03', 'RESERVE',  true),
  ( 6, 1, 1, 'A-25-01-01', 'INBOUND',  true),
  ( 7, 1, 2, 'B-25-01-01', 'OUTBOUND', true),
  ( 8, 1, 1, 'A-01-03-01', 'PICK',     false),
  ( 9, 1, 2, 'B-01-01-01', 'PICK',     true),
  (10, 1, 2, 'B-01-01-03', 'RESERVE',  true),
  (11, 2, 3, 'A-01-01-01', 'PICK',     true),
  (12, 2, 3, 'A-01-01-03', 'RESERVE',  true),
  (13, 3, 4, 'A-01-01-01', 'PICK',     true),
  (14, 1, 1, 'A-02-01-01', 'PICK',     true),
  (15, 1, 1, 'A-02-01-03', 'RESERVE',  true);

INSERT INTO users (user_id, login_id, password_hash, user_name, role, is_active) OVERRIDING SYSTEM VALUE VALUES
  (1, 'admin0001', '$2a$10$6mDk.69cCMvIyLYMOS05o.RfMTfCgj9QRdAEaHq2/bZqcYJRmBdku', '管理者 一郎', 'ADMIN',    true),
  (2, 'op0001',    '$2a$10$6mDk.69cCMvIyLYMOS05o.RfMTfCgj9QRdAEaHq2/bZqcYJRmBdku', '作業者 一郎', 'OPERATOR', true),
  (3, 'op0002',    '$2a$10$6mDk.69cCMvIyLYMOS05o.RfMTfCgj9QRdAEaHq2/bZqcYJRmBdku', '作業者 二郎', 'OPERATOR', true),
  (4, 'op0003',    '$2a$10$6mDk.69cCMvIyLYMOS05o.RfMTfCgj9QRdAEaHq2/bZqcYJRmBdku', '作業者 三郎', 'OPERATOR', false),
  (5, 'vw0001',    '$2a$10$6mDk.69cCMvIyLYMOS05o.RfMTfCgj9QRdAEaHq2/bZqcYJRmBdku', '閲覧者 一郎', 'VIEWER',   true),
  (6, 'op0004',    '$2a$10$6mDk.69cCMvIyLYMOS05o.RfMTfCgj9QRdAEaHq2/bZqcYJRmBdku', '作業者 四郎', 'OPERATOR', true);

-- op0001: 倉庫1、op0002: 倉庫2、op0003: 倉庫1（無効）、vw0001: 倉庫2・1、op0004: 倉庫3・1・2（昇順になることを確かめる）
INSERT INTO user_warehouses (user_id, warehouse_id) VALUES
  (2, 1), (3, 2), (4, 1), (5, 2), (5, 1), (6, 3), (6, 1), (6, 2);

INSERT INTO items (item_id, owner_id, sku_code, item_name, jan_code, category_code, unit_price, weight_g,
                   lot_managed, expiry_managed, status, version, created_at, updated_at) OVERRIDING SYSTEM VALUE VALUES
  ( 1, 1, 'SKU-0000001', '国産りんごジュース 1L', '4900000000001', 'FOOD01',  298.00, 1080, true,  true,  'ACTIVE',   0, '2026-11-01T00:00:00.123456Z', '2026-11-01T00:00:00.123456Z'),
  ( 2, 1, 'SKU-0000002', 'ボールペン 黒',         NULL,            'DAILY01', 120.00,   10, false, false, 'ACTIVE',   0, '2026-11-01T00:00:00.123456Z', '2026-11-01T00:00:00.123456Z'),
  ( 3, 1, 'SKU-0000003', '冷凍ギョウザ 12個入',   '4900000000003', 'FOOD02',  450.50,  300, false, true,  'ACTIVE',   0, '2026-11-01T00:00:00.123456Z', '2026-11-01T00:00:00.123456Z'),
  ( 4, 1, 'SKU-0000004', '廃番 りんごジャム',     NULL,            'FOOD01',  500.00,  250, false, false, 'INACTIVE', 3, '2026-11-01T00:00:00.123456Z', '2026-11-05T00:00:00.999999Z'),
  ( 5, 1, 'SKU-0000005', 'ロット管理 洗剤',       '4900000000005', 'DAILY02', 398.00,  800, true,  false, 'ACTIVE',   0, '2026-11-01T00:00:00.123456Z', '2026-11-01T00:00:00.123456Z'),
  ( 6, 1, 'SKU-0000006', '同時引当テスト用 水 2L', NULL,           'FOOD03',   98.00, 2050, false, false, 'ACTIVE',   0, '2026-11-01T00:00:00.123456Z', '2026-11-01T00:00:00.123456Z'),
  ( 7, 1, 'SKU-0001001', '割引50%_セール品\りんご', NULL,          'FOOD01',    0.00,    0, false, false, 'ACTIVE',   0, '2026-11-01T00:00:00.123456Z', '2026-11-01T00:00:00.123456Z'),
  ( 8, 1, 'SKU-0001002', '割引500円 セール品',    NULL,            'FOOD01', 9999999999.99, 1000000, false, false, 'ACTIVE', 0, '2026-11-01T00:00:00.123456Z', '2026-11-01T00:00:00.123456Z'),
  ( 9, 2, 'SKU-0000001', 'ティッシュ 5箱',        '4900000000009', 'DAILY03', 398.00, 1200, false, false, 'ACTIVE',   0, '2026-11-01T00:00:00.123456Z', '2026-11-01T00:00:00.123456Z'),
  (10, 2, 'SKU-0000010', 'トイレットペーパー 12R', NULL,           'DAILY03', 498.00, 2000, false, false, 'ACTIVE',   0, '2026-11-01T00:00:00.123456Z', '2026-11-01T00:00:00.123456Z');

-- =========================================================
-- 在庫（倉庫1・荷主1が中心。引当の並び順を確かめられるように置く）
-- =========================================================
INSERT INTO inventories (inventory_id, warehouse_id, location_id, owner_id, item_id, lot_no, expiry_date, status,
                         on_hand_qty, allocated_qty, version, created_at, updated_at) OVERRIDING SYSTEM VALUE VALUES
  -- 商品1（ロット・期限管理）
  ( 1, 1,  1, 1, 1, 'L20261201', '2027-06-30', 'AVAILABLE', 120, 0, 0, '2026-11-01T00:00:00.123456Z', '2026-11-01T00:00:00.123456Z'),
  ( 2, 1,  3, 1, 1, 'L20261101', '2027-03-31', 'AVAILABLE',  50, 0, 0, '2026-11-01T00:00:00.123456Z', '2026-11-01T00:00:00.123456Z'),
  ( 3, 1,  2, 1, 1, 'L20261102', '2027-03-31', 'AVAILABLE',  30, 0, 0, '2026-11-01T00:00:00.123456Z', '2026-11-01T00:00:00.123456Z'),
  ( 4, 1,  4, 1, 1, 'L20261001', '2026-12-05', 'AVAILABLE',  10, 0, 0, '2026-11-01T00:00:00.123456Z', '2026-11-01T00:00:00.123456Z'),
  ( 5, 1,  8, 1, 1, 'L20260901', '2027-01-31', 'AVAILABLE', 100, 0, 0, '2026-11-01T00:00:00.123456Z', '2026-11-01T00:00:00.123456Z'),
  ( 6, 1,  6, 1, 1, 'L20260902', '2027-01-15', 'AVAILABLE', 100, 0, 0, '2026-11-01T00:00:00.123456Z', '2026-11-01T00:00:00.123456Z'),
  ( 7, 1,  1, 1, 1, 'L20261201', '2027-06-30', 'HOLD',       20, 0, 0, '2026-11-01T00:00:00.123456Z', '2026-11-01T00:00:00.123456Z'),
  ( 8, 1,  5, 1, 1, 'L20261201', '2027-06-30', 'DAMAGED',    10, 0, 0, '2026-11-01T00:00:00.123456Z', '2026-11-01T00:00:00.123456Z'),
  -- 商品2（管理なし）。在庫9は出荷指示2で10引当済み
  ( 9, 1,  1, 1, 2, '',          NULL,         'AVAILABLE', 200, 10, 1, '2026-11-01T00:00:00.123456Z', '2026-11-02T00:00:00.123456Z'),
  (10, 1,  4, 1, 2, '',          NULL,         'AVAILABLE',   0, 0, 0, '2026-11-01T00:00:00.123456Z', '2026-11-01T00:00:00.123456Z'),
  (11, 1,  3, 1, 2, '',          NULL,         'AVAILABLE', 300, 0, 0, '2026-11-01T00:00:00.123456Z', '2026-11-01T00:00:00.123456Z'),
  -- 商品3（期限のみ）。同じ期限なら PICK が先
  (12, 1, 10, 1, 3, '',          '2027-02-28', 'AVAILABLE',  40, 0, 0, '2026-11-01T00:00:00.123456Z', '2026-11-01T00:00:00.123456Z'),
  (13, 1,  9, 1, 3, '',          '2027-02-28', 'AVAILABLE',  40, 0, 0, '2026-11-01T00:00:00.123456Z', '2026-11-01T00:00:00.123456Z'),
  (14, 1, 14, 1, 3, '',          NULL,         'AVAILABLE',   5, 0, 0, '2026-11-01T00:00:00.123456Z', '2026-11-01T00:00:00.123456Z'),
  -- 商品5（ロットのみ）
  (15, 1,  2, 1, 5, 'L001',      NULL,         'AVAILABLE',   5, 0, 0, '2026-11-01T00:00:00.123456Z', '2026-11-01T00:00:00.123456Z'),
  -- 商品6（同時引当テスト用。100並列 × 2個に対して100個）
  (16, 1,  2, 1, 6, '',          NULL,         'AVAILABLE', 100, 0, 0, '2026-11-01T00:00:00.123456Z', '2026-11-01T00:00:00.123456Z'),
  -- 倉庫2
  (17, 2, 11, 1, 1, 'L20261101', '2027-01-31', 'AVAILABLE',  25, 0, 0, '2026-11-01T00:00:00.123456Z', '2026-11-01T00:00:00.123456Z'),
  (18, 2, 11, 2, 9, '',          NULL,         'AVAILABLE', 100, 0, 0, '2026-11-01T00:00:00.123456Z', '2026-11-01T00:00:00.123456Z'),
  (19, 2, 12, 2, 10, '',         NULL,         'HOLD',       30, 0, 0, '2026-11-01T00:00:00.123456Z', '2026-11-01T00:00:00.123456Z'),
  -- 倉庫3（op0001 からは見えない）
  (20, 3, 13, 1, 2, '',          NULL,         'AVAILABLE',  50, 0, 0, '2026-11-01T00:00:00.123456Z', '2026-11-01T00:00:00.123456Z');

-- 受払履歴（商品1・倉庫1）。JSTの日付の境界を確かめる
-- 2026-11-30T15:00:00Z = 2026-12-01 00:00 JST
INSERT INTO inventory_transactions (txn_id, warehouse_id, owner_id, item_id, location_id, inventory_id, lot_no, expiry_date,
                                    txn_type, qty, ref_type, ref_id, user_id, occurred_at) OVERRIDING SYSTEM VALUE VALUES
  (1, 1, 1, 1, 1, 1, 'L20261201', '2027-06-30', 'RECEIVE',  100, 'INBOUND_PLAN',   2,    2, '2026-11-30T14:59:59.999999Z'),
  (2, 1, 1, 1, 1, 1, 'L20261201', '2027-06-30', 'RECEIVE',   30, 'INBOUND_PLAN',   2,    2, '2026-11-30T15:00:00.000000Z'),
  (3, 1, 1, 1, 1, 1, 'L20261201', '2027-06-30', 'SHIP',      -3, 'OUTBOUND_ORDER', 3,    2, '2026-12-03T01:23:45.678901Z'),
  (4, 1, 1, 1, 1, 1, 'L20261201', '2027-06-30', 'MOVE_OUT',  -5, 'INVENTORY_MOVE', NULL, 2, '2026-12-03T01:23:45.678901Z'),
  (5, 1, 1, 1, 3, 2, 'L20261101', '2027-03-31', 'MOVE_IN',    5, 'INVENTORY_MOVE', NULL, 2, '2026-12-03T01:23:45.678901Z'),
  (6, 1, 1, 1, 1, 1, 'L20261201', '2027-06-30', 'ADJUST',    -2, 'ADJUST',         NULL, 1, '2026-12-10T14:59:59.999999Z'),
  (7, 1, 1, 1, 1, 1, 'L20261201', '2027-06-30', 'ADJUST',     1, NULL,             NULL, 1, '2026-12-10T15:00:00.000000Z'),
  (8, 2, 1, 1, 11, 17, 'L20261101', '2027-01-31', 'RECEIVE', 25, 'INBOUND_PLAN',   4,    3, '2026-12-02T00:00:00.000000Z');

-- =========================================================
-- 入荷
-- =========================================================
INSERT INTO inbound_plans (inbound_plan_id, warehouse_id, owner_id, plan_no, supplier_name, planned_date, status, version,
                           created_by, created_at, updated_at) OVERRIDING SYSTEM VALUE VALUES
  (1, 1, 1, 'IP-20261210-0001', '東日本食品株式会社', '2026-12-10', 'PLANNED',   0, 2, '2026-12-01T00:00:00.123456Z', '2026-12-01T00:00:00.123456Z'),
  (2, 1, 1, 'IP-20261130-0001', '東日本食品株式会社', '2026-11-30', 'COMPLETED', 1, 2, '2026-11-29T00:00:00.123456Z', '2026-11-30T00:00:00.123456Z'),
  (3, 1, 1, 'IP-20261210-0002', '東日本食品株式会社', '2026-12-10', 'RECEIVING', 1, 2, '2026-12-01T00:00:00.123456Z', '2026-12-02T00:00:00.123456Z'),
  (4, 2, 1, 'IP-20261202-0001', '東日本食品株式会社', '2026-12-02', 'COMPLETED', 1, 3, '2026-12-01T00:00:00.123456Z', '2026-12-02T00:00:00.123456Z'),
  (5, 2, 2, 'IP-20261210-0001', '西日本日用品株式会社', '2026-12-10', 'PLANNED', 0, 3, '2026-12-01T00:00:00.123456Z', '2026-12-01T00:00:00.123456Z'),
  (6, 1, 1, 'IP-20261210-0003', '東日本食品株式会社', '2026-12-10', 'CANCELLED', 1, 2, '2026-12-01T00:00:00.123456Z', '2026-12-02T00:00:00.123456Z');

INSERT INTO inbound_plan_lines (inbound_plan_line_id, inbound_plan_id, line_no, item_id, lot_no, expiry_date, planned_qty, received_qty) OVERRIDING SYSTEM VALUE VALUES
  ( 1, 1, 1, 1, 'L20261210', '2027-12-31', 100, 0),
  ( 2, 1, 2, 2, '',          NULL,          50, 0),
  ( 3, 1, 3, 3, '',          '2027-02-28',  40, 0),
  ( 4, 2, 1, 1, 'L20261201', '2027-06-30', 130, 130),
  ( 5, 3, 1, 2, '',          NULL,          20, 15),
  ( 6, 3, 2, 5, 'L002',      NULL,          10, 0),
  ( 7, 4, 1, 1, 'L20261101', '2027-01-31',  25, 25),
  ( 8, 5, 1, 9, '',          NULL,          10, 0),
  ( 9, 6, 1, 2, '',          NULL,          10, 0);

-- =========================================================
-- 出荷
-- =========================================================
INSERT INTO outbound_orders (outbound_order_id, warehouse_id, owner_id, order_no, requested_ship_date, priority,
                             ship_to_name, ship_to_postal_code, ship_to_prefecture, ship_to_address, ship_to_phone,
                             status, allocated_at, shipped_at, cancelled_at, version, created_by, created_at, updated_at) OVERRIDING SYSTEM VALUE VALUES
  (1, 1, 1, 'SO-20261210-000001', '2026-12-11', 5, '山田 太郎', '1000001', '東京都', '千代田区千代田1-1', '03-0000-0000',
      'RECEIVED',  NULL, NULL, NULL, 0, 2, '2026-12-01T01:00:00.123456Z', '2026-12-01T01:00:00.123456Z'),
  (2, 1, 1, 'SO-20261210-000002', '2026-12-11', 3, '鈴木 花子', '5300001', '大阪府', '大阪市北区梅田1-1', '06-0000-0000',
      'ALLOCATED', '2026-12-02T00:00:00.123456Z', NULL, NULL, 1, 2, '2026-12-01T02:00:00.123456Z', '2026-12-02T00:00:00.123456Z'),
  (3, 1, 1, 'SO-20261203-000001', '2026-12-03', 5, '佐藤 次郎', '8100001', '福岡県', '福岡市中央区天神1-1', '092-000-0000',
      'SHIPPED',   '2026-12-02T00:00:00.123456Z', '2026-12-03T01:23:45.678901Z', NULL, 2, 2, '2026-12-01T03:00:00.123456Z', '2026-12-03T01:23:45.678901Z'),
  (4, 1, 1, 'SO-20261212-000001', '2026-12-12', 1, '高橋 三郎', '0600001', '北海道', '札幌市中央区北1条西1', '011-000-0000',
      'CANCELLED', NULL, NULL, '2026-12-02T00:00:00.123456Z', 1, 2, '2026-12-01T04:00:00.123456Z', '2026-12-02T00:00:00.123456Z'),
  (5, 2, 2, 'SO-20261210-000001', '2026-12-10', 5, '田中 四郎', '4600001', '愛知県', '名古屋市中区三の丸1-1', '052-000-0000',
      'RECEIVED',  NULL, NULL, NULL, 0, 3, '2026-12-01T05:00:00.123456Z', '2026-12-01T05:00:00.123456Z'),
  (6, 1, 1, 'SO-20261217-000001', '2026-12-17', 9, '伊藤 五郎', '9800001', '宮城県', '仙台市青葉区1-1', '022-000-0000',
      'RECEIVED',  NULL, NULL, NULL, 0, 2, '2026-12-01T06:00:00.123456Z', '2026-12-01T06:00:00.123456Z'),
  (7, 1, 1, 'SO-20261211-000003', '2026-12-11', 5, '渡辺 六郎', '1000001', '東京都', '千代田区千代田2-2', '03-1111-1111',
      'RECEIVED',  NULL, NULL, NULL, 0, 2, '2026-12-01T07:00:00.123456Z', '2026-12-01T07:00:00.123456Z'),
  (8, 1, 2, 'SO-20261211-000001', '2026-12-11', 5, '小林 七郎', '1000001', '東京都', '千代田区千代田3-3', '03-2222-2222',
      'RECEIVED',  NULL, NULL, NULL, 0, 1, '2026-12-01T08:00:00.123456Z', '2026-12-01T08:00:00.123456Z');

INSERT INTO outbound_order_lines (outbound_order_line_id, outbound_order_id, line_no, item_id, ordered_qty, allocated_qty, shipped_qty) OVERRIDING SYSTEM VALUE VALUES
  ( 1, 1, 1, 1, 3, 0, 0),
  ( 2, 1, 2, 2, 5, 0, 0),
  ( 3, 2, 1, 2, 10, 10, 0),
  ( 4, 3, 1, 1, 3, 3, 3),
  ( 5, 4, 1, 2, 4, 0, 0),
  ( 6, 5, 1, 9, 2, 0, 0),
  ( 7, 6, 1, 3, 1, 0, 0),
  ( 8, 7, 2, 1, 200, 0, 0),
  ( 9, 7, 1, 3, 100, 0, 0),
  (10, 7, 3, 2, 1, 0, 0),
  (11, 8, 1, 9, 1, 0, 0);

INSERT INTO allocations (allocation_id, outbound_order_line_id, inventory_id, qty, created_at) OVERRIDING SYSTEM VALUE VALUES
  (1, 3, 9, 10, '2026-12-02T00:00:00.123456Z'),
  (2, 4, 1,  3, '2026-12-02T00:00:00.123456Z');

-- 採番を明示した値の次から始める
SELECT setval(pg_get_serial_sequence('warehouses', 'warehouse_id'), 100);
SELECT setval(pg_get_serial_sequence('owners', 'owner_id'), 100);
SELECT setval(pg_get_serial_sequence('zones', 'zone_id'), 100);
SELECT setval(pg_get_serial_sequence('locations', 'location_id'), 100);
SELECT setval(pg_get_serial_sequence('users', 'user_id'), 100);
SELECT setval(pg_get_serial_sequence('items', 'item_id'), 100);
SELECT setval(pg_get_serial_sequence('inventories', 'inventory_id'), 100);
SELECT setval(pg_get_serial_sequence('inventory_transactions', 'txn_id'), 100);
SELECT setval(pg_get_serial_sequence('inbound_plans', 'inbound_plan_id'), 100);
SELECT setval(pg_get_serial_sequence('inbound_plan_lines', 'inbound_plan_line_id'), 100);
SELECT setval(pg_get_serial_sequence('outbound_orders', 'outbound_order_id'), 100);
SELECT setval(pg_get_serial_sequence('outbound_order_lines', 'outbound_order_line_id'), 100);
SELECT setval(pg_get_serial_sequence('allocations', 'allocation_id'), 100);

COMMIT;
