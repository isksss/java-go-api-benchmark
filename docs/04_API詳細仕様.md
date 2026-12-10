---
created: "2026-12-10"
tags:
  - spec
---
# 04_API詳細仕様

[在庫管理API性能比較](README.md) の仕様書。計測対象のAPI（[01_システム概要と機能一覧](01_システム概要と機能一覧.md) の★）を定義する。共通ルールは [03_API共通仕様](03_API共通仕様.md)、発行するSQLは [05_標準SQL](05_標準SQL.md)。

## API一覧

| ID | メソッド | パス | 機能 | ロール |
| --- | --- | --- | --- | --- |
| A01 | POST | `/api/v1/auth/login` | ログイン | 不要 |
| A02 | GET | `/health` | ヘルスチェック | 不要 |
| A03 | GET | `/health/db` | DBヘルスチェック | 不要 |
| A04 | GET | `/api/v1/items/{itemId}` | 商品詳細 | 全員 |
| A05 | GET | `/api/v1/items` | 商品検索 | 全員 |
| A06 | POST | `/api/v1/items` | 商品登録 | ADMIN |
| A07 | PUT | `/api/v1/items/{itemId}` | 商品更新 | ADMIN |
| A08 | GET | `/api/v1/inventories` | 在庫照会 | 全員 |
| A09 | GET | `/api/v1/inventories/summary` | 在庫サマリ | 全員 |
| A10 | GET | `/api/v1/items/{itemId}/transactions` | 受払履歴 | 全員 |
| A11 | POST | `/api/v1/inbound-plans` | 入荷予定登録 | ADMIN, OPERATOR |
| A12 | POST | `/api/v1/inbound-plans/{inboundPlanId}/receipts` | 入荷実績登録 | ADMIN, OPERATOR |
| A13 | POST | `/api/v1/inventory-moves` | ロケーション移動 | ADMIN, OPERATOR |
| A14 | POST | `/api/v1/outbound-orders` | 出荷指示登録 | ADMIN, OPERATOR |
| A15 | POST | `/api/v1/outbound-orders/bulk` | 出荷指示一括登録 | ADMIN, OPERATOR |
| A16 | GET | `/api/v1/outbound-orders/{outboundOrderId}` | 出荷指示詳細 | 全員 |
| A17 | GET | `/api/v1/outbound-orders` | 出荷指示検索 | 全員 |
| A18 | POST | `/api/v1/outbound-orders/{outboundOrderId}/allocate` | 引当 | ADMIN, OPERATOR |
| A19 | POST | `/api/v1/outbound-orders/{outboundOrderId}/ship` | 出荷確定 | ADMIN, OPERATOR |
| A20 | POST | `/api/v1/outbound-orders/{outboundOrderId}/cancel` | 出荷指示取消 | ADMIN, OPERATOR |

パスパラメータのIDは1以上の整数。数値として解釈できない・0以下のときは `404 NOT_FOUND`。

## 共通の表記

- 「必須」: `REQUIRED` の対象
- 「パターン」: 正規表現（全体一致）。違反は `INVALID_FORMAT`
- 「長さ」: 文字数の範囲。超過は `TOO_LONG`
- 「範囲」: 数値・件数の範囲。範囲外は `OUT_OF_RANGE`
- `{now}`: リクエスト受付時の現在時刻（[02_データモデル](02_データモデル.md) の方針）
- `{userId}`: JWTの `sub`

## レスポンスの部品

### Item

```json
{
  "itemId": 1,
  "ownerId": 1,
  "skuCode": "SKU-0000001",
  "itemName": "国産りんごジュース 1L",
  "janCode": "4900000000001",
  "categoryCode": "FOOD01",
  "unitPrice": "298.00",
  "weightG": 1080,
  "lotManaged": true,
  "expiryManaged": true,
  "status": "ACTIVE",
  "version": 0,
  "createdAt": "2026-12-10T01:23:45.678Z",
  "updatedAt": "2026-12-10T01:23:45.678Z"
}
```

`janCode` は無ければ `null`。

### Inventory

```json
{
  "inventoryId": 1,
  "warehouseId": 1,
  "locationId": 10,
  "locationCode": "A-01-01-01",
  "ownerId": 1,
  "itemId": 1,
  "skuCode": "SKU-0000001",
  "itemName": "国産りんごジュース 1L",
  "lotNo": "L20261201",
  "expiryDate": "2027-06-30",
  "status": "AVAILABLE",
  "onHandQty": 120,
  "allocatedQty": 20,
  "availableQty": 100,
  "updatedAt": "2026-12-10T01:23:45.678Z"
}
```

- `lotNo` はDBが `''` なら `null`。`expiryDate` は無ければ `null`
- `availableQty` = `onHandQty - allocatedQty`（ステータスに関係なく計算する）

### InboundPlan

```json
{
  "inboundPlanId": 1,
  "warehouseId": 1,
  "ownerId": 1,
  "planNo": "IP-20261210-0001",
  "supplierName": "東日本食品株式会社",
  "plannedDate": "2026-12-10",
  "status": "PLANNED",
  "version": 0,
  "lines": [
    {
      "inboundPlanLineId": 1,
      "lineNo": 1,
      "itemId": 1,
      "skuCode": "SKU-0000001",
      "lotNo": "L20261201",
      "expiryDate": "2027-06-30",
      "plannedQty": 100,
      "receivedQty": 0
    }
  ],
  "createdAt": "2026-12-10T01:23:45.678Z",
  "updatedAt": "2026-12-10T01:23:45.678Z"
}
```

`lines` は `lineNo` の昇順。

### OutboundOrder

```json
{
  "outboundOrderId": 1,
  "warehouseId": 1,
  "ownerId": 1,
  "orderNo": "SO-20261210-000001",
  "requestedShipDate": "2026-12-11",
  "priority": 5,
  "shipTo": {
    "name": "山田 太郎",
    "postalCode": "1000001",
    "prefecture": "東京都",
    "address": "千代田区千代田1-1",
    "phone": "03-0000-0000"
  },
  "status": "ALLOCATED",
  "version": 1,
  "lines": [
    {
      "outboundOrderLineId": 1,
      "lineNo": 1,
      "itemId": 1,
      "skuCode": "SKU-0000001",
      "itemName": "国産りんごジュース 1L",
      "orderedQty": 3,
      "allocatedQty": 3,
      "shippedQty": 0,
      "allocations": [
        {
          "allocationId": 1,
          "inventoryId": 1,
          "locationCode": "A-01-01-01",
          "lotNo": "L20261201",
          "expiryDate": "2027-06-30",
          "qty": 3
        }
      ]
    }
  ],
  "allocatedAt": "2026-12-10T01:23:45.678Z",
  "shippedAt": null,
  "cancelledAt": null,
  "createdAt": "2026-12-10T01:23:45.678Z",
  "updatedAt": "2026-12-10T01:23:45.678Z"
}
```

- `lines` は `lineNo` の昇順、`allocations` は `allocationId` の昇順
- 出荷確定後も `allocations` は残る。取消すると `allocations` は削除され `[]` になる

---

## A01 ログイン

`POST /api/v1/auth/login`

リクエスト:

```json
{"loginId":"op0001","password":"password"}
```

| 項目 | 必須 | ルール |
| --- | --- | --- |
| `loginId` | ○ | 長さ 1〜50 |
| `password` | ○ | 長さ 1〜72 |

処理:

1. `login_id` でユーザーを取得し、担当倉庫IDを昇順で取得する
2. ユーザーが無い・無効（`is_active = false`）・パスワード不一致のときは `401 UNAUTHORIZED`（理由は区別しない。ユーザーが無いときもbcrypt比較の時間をかけなくてよい）
3. JWTを発行する

レスポンス `200`:

```json
{"accessToken":"eyJ...","tokenType":"Bearer","expiresIn":3600}
```

## A04 商品詳細

`GET /api/v1/items/{itemId}`

- 無ければ `404`
- レスポンス `200`: Item

## A05 商品検索

`GET /api/v1/items?ownerId=1&keyword=SKU-00&status=ACTIVE&page=1&size=50`

| 項目 | 必須 | ルール |
| --- | --- | --- |
| `ownerId` | ○ | 範囲 1以上 |
| `keyword` |  | 長さ 1〜50。`sku_code` の前方一致 **または** `item_name` の部分一致（大文字小文字を区別する）。`%` `_` `\` はエスケープする |
| `status` |  | `ACTIVE` / `INACTIVE` |
| `page`, `size` |  | [03_API共通仕様](03_API共通仕様.md) のページング |

- 数値として解釈できないクエリ値は `INVALID_FORMAT`
- 並び順: `sku_code` 昇順
- 存在しない `ownerId` は `0件` として返す（エラーにしない）
- レスポンス `200`: ページング形式で `items` は Item の配列

## A06 商品登録

`POST /api/v1/items`

```json
{
  "ownerId": 1,
  "skuCode": "SKU-9000001",
  "itemName": "テスト商品",
  "janCode": null,
  "categoryCode": "FOOD01",
  "unitPrice": "298.00",
  "weightG": 1080,
  "lotManaged": true,
  "expiryManaged": false
}
```

| 項目 | 必須 | ルール |
| --- | --- | --- |
| `ownerId` | ○ | 範囲 1以上 |
| `skuCode` | ○ | パターン `^[A-Z0-9-]+$`、長さ 1〜30 |
| `itemName` | ○ | 長さ 1〜200 |
| `janCode` |  | パターン `^[0-9]{13}$`（チェックデジットは検証しない） |
| `categoryCode` | ○ | パターン `^[A-Z0-9]+$`、長さ 1〜10 |
| `unitPrice` | ○ | パターン `^(0|[1-9][0-9]{0,9})(\.[0-9]{1,2})?$`。保存時は小数2桁 |
| `weightG` | ○ | 範囲 0〜1000000 |
| `lotManaged` | ○ | 真偽値 |
| `expiryManaged` | ○ | 真偽値 |

処理:

1. `ownerId` の荷主が無ければ `422 INVALID_REFERENCE`（`field: ownerId`）
2. `(ownerId, skuCode)` が既にあれば `409 DUPLICATE`（`details: [{"field":"skuCode","reason":"DUPLICATE_VALUE"}]`）。一意制約違反で判定してよい
3. `status = ACTIVE`、`version = 0` で登録

レスポンス `201`: Item

## A07 商品更新

`PUT /api/v1/items/{itemId}`

```json
{
  "itemName": "テスト商品（改）",
  "janCode": "4900000000001",
  "categoryCode": "FOOD02",
  "unitPrice": "310.00",
  "weightG": 1100,
  "status": "ACTIVE",
  "version": 0
}
```

| 項目 | 必須 | ルール |
| --- | --- | --- |
| `itemName` | ○ | A06と同じ |
| `janCode` |  | A06と同じ。`null` なら `null` に更新 |
| `categoryCode` | ○ | A06と同じ |
| `unitPrice` | ○ | A06と同じ |
| `weightG` | ○ | A06と同じ |
| `status` | ○ | `ACTIVE` / `INACTIVE` |
| `version` | ○ | 範囲 0以上 |

- `ownerId`・`skuCode`・`lotManaged`・`expiryManaged` は変更できない（送られても無視）
- 処理: `version` 一致を条件に1文で更新する（[05_標準SQL](05_標準SQL.md) Q07）。0件更新なら、商品が無ければ `404`、あれば `409 VERSION_CONFLICT`
- レスポンス `200`: 更新後の Item（`version` は +1）

## A08 在庫照会

`GET /api/v1/inventories?warehouseId=1&ownerId=1&itemId=1&locationCode=A-01&lotNo=L1&status=AVAILABLE&expiryBefore=2027-01-01&includeZero=false&page=1&size=50`

| 項目 | 必須 | ルール |
| --- | --- | --- |
| `warehouseId` | ○ | 範囲 1以上。倉庫スコープ判定の対象 |
| `ownerId` |  | 範囲 1以上 |
| `itemId` |  | 範囲 1以上 |
| `locationCode` |  | 長さ 1〜20。前方一致 |
| `lotNo` |  | 長さ 1〜20。完全一致 |
| `status` |  | `AVAILABLE` / `HOLD` / `DAMAGED` |
| `expiryBefore` |  | 日付。`expiry_date < expiryBefore`（期限なしの在庫は除外） |
| `includeZero` |  | `true` / `false`（既定 `false`）。`false` なら `on_hand_qty > 0` のみ |

- `ownerId`・`itemId`・`locationCode` のどれも無ければ `400`（`field: "itemId,locationCode,ownerId"`, `reason: REQUIRED_ONE_OF`）
- 並び順: `location_code` 昇順、`inventory_id` 昇順
- レスポンス `200`: ページング形式で `items` は Inventory の配列

## A09 在庫サマリ

`GET /api/v1/inventories/summary?warehouseId=1&ownerId=1&page=1&size=50`

| 項目 | 必須 | ルール |
| --- | --- | --- |
| `warehouseId` | ○ | 範囲 1以上。倉庫スコープ判定の対象 |
| `ownerId` | ○ | 範囲 1以上 |

- 対象: 倉庫・荷主が一致し `on_hand_qty > 0` の在庫を商品ごとに集計
- 並び順: `sku_code` 昇順。`totalCount` は商品数

`items` の要素:

```json
{
  "itemId": 1,
  "skuCode": "SKU-0000001",
  "itemName": "国産りんごジュース 1L",
  "onHandQty": 500,
  "allocatedQty": 40,
  "availableQty": 430,
  "holdQty": 20,
  "damagedQty": 10,
  "locationCount": 4,
  "nearestExpiryDate": "2027-03-31"
}
```

| 項目 | 計算 |
| --- | --- |
| `onHandQty` | 全ステータスの `on_hand_qty` の合計 |
| `allocatedQty` | 全ステータスの `allocated_qty` の合計 |
| `availableQty` | `AVAILABLE` の `on_hand_qty - allocated_qty` の合計 |
| `holdQty` | `HOLD` の `on_hand_qty` の合計 |
| `damagedQty` | `DAMAGED` の `on_hand_qty` の合計 |
| `locationCount` | 在庫があるロケーションの数（重複なし） |
| `nearestExpiryDate` | `AVAILABLE` かつ引当可能数 > 0 の在庫の最小 `expiry_date`。無ければ `null` |

## A10 受払履歴

`GET /api/v1/items/{itemId}/transactions?warehouseId=1&from=2026-12-01&to=2026-12-10&page=1&size=50`

| 項目 | 必須 | ルール |
| --- | --- | --- |
| `warehouseId` | ○ | 範囲 1以上。倉庫スコープ判定の対象 |
| `from` | ○ | 日付 |
| `to` | ○ | 日付。`from <= to` かつ期間は31日以内（違反は `field: to`, `OUT_OF_RANGE`） |

- 日付は **日本時間（Asia/Tokyo）** で解釈する。`from` の 00:00 JST 以上、`to` の翌日 00:00 JST 未満
- 商品が無ければ `404`
- 並び順: `occurred_at` 降順、`txn_id` 降順

`items` の要素:

```json
{
  "txnId": 1001,
  "txnType": "SHIP",
  "qty": -3,
  "locationCode": "A-01-01-01",
  "lotNo": "L20261201",
  "expiryDate": "2027-06-30",
  "refType": "OUTBOUND_ORDER",
  "refId": 1,
  "userId": 12,
  "occurredAt": "2026-12-10T01:23:45.678Z"
}
```

## A11 入荷予定登録

`POST /api/v1/inbound-plans`

```json
{
  "warehouseId": 1,
  "ownerId": 1,
  "planNo": "IP-20261210-0001",
  "supplierName": "東日本食品株式会社",
  "plannedDate": "2026-12-10",
  "lines": [
    {"lineNo": 1, "itemId": 1, "lotNo": "L20261201", "expiryDate": "2027-06-30", "plannedQty": 100}
  ]
}
```

| 項目 | 必須 | ルール |
| --- | --- | --- |
| `warehouseId` | ○ | 範囲 1以上。倉庫スコープ判定の対象 |
| `ownerId` | ○ | 範囲 1以上 |
| `planNo` | ○ | パターン `^[A-Z0-9-]+$`、長さ 1〜20 |
| `supplierName` | ○ | 長さ 1〜100 |
| `plannedDate` | ○ | 日付 |
| `lines` | ○ | 件数 1〜100 |
| `lines[].lineNo` | ○ | 範囲 1〜999。配列内で重複不可（`DUPLICATE_VALUE`、2つ目以降の要素に付ける） |
| `lines[].itemId` | ○ | 範囲 1以上 |
| `lines[].lotNo` |  | パターン `^[A-Za-z0-9-]+$`、長さ 1〜20 |
| `lines[].expiryDate` |  | 日付 |
| `lines[].plannedQty` | ○ | 範囲 1〜1000000 |

処理:

1. 倉庫が無ければ `422 INVALID_REFERENCE`（`field: warehouseId`）、荷主が無ければ同じく `ownerId`
2. 各明細の商品を一括取得し、次を確認する（違反はまとめて返す）
   - 商品が無い、荷主が違う、`INACTIVE` → `422 INVALID_REFERENCE`（`lines[i].itemId`）
   - ここまでで `INVALID_REFERENCE` があれば返して終了
   - `lot_managed = true` で `lotNo` が無い、`false` で `lotNo` がある → `422 RULE_VIOLATION`（`lines[i].lotNo`）
   - `expiry_managed` と `expiryDate` も同じ（`lines[i].expiryDate`）
3. `(ownerId, planNo)` が既にあれば `409 DUPLICATE`（`field: planNo`）
4. 見出し（`status = PLANNED`）と明細を登録

レスポンス `201`: InboundPlan

## A12 入荷実績登録

`POST /api/v1/inbound-plans/{inboundPlanId}/receipts`

```json
{
  "lines": [
    {"lineNo": 1, "qty": 50, "locationCode": "A-01-01-01"}
  ]
}
```

| 項目 | 必須 | ルール |
| --- | --- | --- |
| `lines` | ○ | 件数 1〜100 |
| `lines[].lineNo` | ○ | 範囲 1〜999。配列内で重複不可 |
| `lines[].qty` | ○ | 範囲 1〜1000000 |
| `lines[].locationCode` | ○ | 長さ 1〜20 |

処理（1トランザクション。デッドロック・在庫行の同時作成はやり直し対象）:

1. 入荷予定を **行ロック付きで** 取得。無ければ `404`。倉庫スコープ判定
2. ステータスが `PLANNED` / `RECEIVING` 以外なら `409 INVALID_STATUS`
3. 入荷予定の全明細を取得。`lineNo` が予定に無ければ `422 INVALID_REFERENCE`（`lines[i].lineNo`）
4. ロケーションを一括取得。入荷予定の倉庫に無い・`is_active = false` なら `422 INVALID_REFERENCE`（`lines[i].locationCode`）
5. `received_qty + qty > planned_qty` なら `422 RULE_VIOLATION`（`lines[i].qty`）
6. 在庫キー（`location_id`, `item_id`, `lot_no`, `expiry_date`）の昇順（`expiry_date` は NULL が先）、同じなら `lineNo` 昇順で、明細ごとに次を行う
   1. 在庫を加算（無ければ `status = AVAILABLE` で作成）
   2. 受払履歴 `RECEIVE`（`qty` 正、`ref_type = INBOUND_PLAN`、`ref_id = inboundPlanId`）を登録
   3. 明細の `received_qty` を加算
7. 全明細で `received_qty = planned_qty` なら `COMPLETED`、そうでなければ `RECEIVING`。`version` +1

レスポンス `200`: 更新後の InboundPlan

## A13 ロケーション移動

`POST /api/v1/inventory-moves`

```json
{"inventoryId": 1, "toLocationCode": "B-01-01-01", "qty": 10}
```

| 項目 | 必須 | ルール |
| --- | --- | --- |
| `inventoryId` | ○ | 範囲 1以上 |
| `toLocationCode` | ○ | 長さ 1〜20 |
| `qty` | ○ | 範囲 1〜1000000 |

処理（1トランザクション。デッドロック・在庫行の同時作成はやり直し対象）:

1. 移動元の在庫を取得（ロックなし）。無ければ `422 INVALID_REFERENCE`（`inventoryId`）。移動元の倉庫で倉庫スコープ判定
2. 移動先ロケーションを取得。同じ倉庫に無い・`is_active = false` なら `422 INVALID_REFERENCE`（`toLocationCode`）
3. 移動元と同じロケーションなら `422 RULE_VIOLATION`（`toLocationCode`）
4. 移動先の在庫行（移動元と同じ荷主・商品・ロット・期限・ステータス）を数量0で作成（既にあれば何もしない）し、IDを得る
5. 移動元・移動先の在庫を **`inventory_id` の昇順で行ロック** する
6. ロック後の移動元で `on_hand_qty - allocated_qty < qty` なら `409 INSUFFICIENT_STOCK`（`field: qty`）
7. 移動元を減算、移動先を加算（それぞれ `version` +1）
8. 受払履歴を2件登録: 移動元 `MOVE_OUT`（`-qty`）、移動先 `MOVE_IN`（`+qty`）。`ref_type = INVENTORY_MOVE`、`ref_id = null`

レスポンス `200`:

```json
{"from": {Inventory}, "to": {Inventory}}
```

## A14 出荷指示登録

`POST /api/v1/outbound-orders`

```json
{
  "warehouseId": 1,
  "ownerId": 1,
  "orderNo": "SO-20261210-000001",
  "requestedShipDate": "2026-12-11",
  "priority": 5,
  "shipTo": {
    "name": "山田 太郎",
    "postalCode": "1000001",
    "prefecture": "東京都",
    "address": "千代田区千代田1-1",
    "phone": "03-0000-0000"
  },
  "lines": [
    {"lineNo": 1, "itemId": 1, "orderedQty": 3}
  ]
}
```

| 項目 | 必須 | ルール |
| --- | --- | --- |
| `warehouseId` | ○ | 範囲 1以上。倉庫スコープ判定の対象 |
| `ownerId` | ○ | 範囲 1以上 |
| `orderNo` | ○ | パターン `^[A-Za-z0-9-]+$`、長さ 1〜30 |
| `requestedShipDate` | ○ | 日付 |
| `priority` |  | 範囲 1〜9。無ければ 5 |
| `shipTo` | ○ | オブジェクト |
| `shipTo.name` | ○ | 長さ 1〜100 |
| `shipTo.postalCode` | ○ | パターン `^[0-9]{7}$` |
| `shipTo.prefecture` | ○ | 長さ 1〜10 |
| `shipTo.address` | ○ | 長さ 1〜200 |
| `shipTo.phone` | ○ | パターン `^[0-9-]{10,15}$` |
| `lines` | ○ | 件数 1〜50 |
| `lines[].lineNo` | ○ | 範囲 1〜999。配列内で重複不可 |
| `lines[].itemId` | ○ | 範囲 1以上。配列内で重複不可 |
| `lines[].orderedQty` | ○ | 範囲 1〜100000 |

処理:

1. 倉庫・荷主・商品の確認は A11 と同じ（`lines[i].itemId` に `INVALID_REFERENCE`）
2. `(ownerId, orderNo)` が既にあれば `409 DUPLICATE`（`field: orderNo`）
3. 見出し（`status = RECEIVED`）と明細を登録

レスポンス `201`: OutboundOrder（`lines[].allocations` は `[]`）

## A15 出荷指示一括登録

`POST /api/v1/outbound-orders/bulk`

```json
{"orders": [ {A14と同じ形式}, ... ]}
```

- `orders`: 必須、件数 1〜100
- 各要素の検証は A14 と同じ。`field` は `orders[3].lines[0].itemId` のように前に付ける
- 同じリクエスト内で `(ownerId, orderNo)` が重複したら `400`（`orders[i].orderNo`, `DUPLICATE_VALUE`、2つ目以降に付ける）
- **全件成功か全件失敗**（1トランザクション）。DBに既にある `orderNo` は `409 DUPLICATE` で、該当する全要素を `details` に入れる
- 倉庫スコープは全要素の `warehouseId` で判定する

レスポンス `201`（`orders` はリクエストと同じ順）:

```json
{"createdCount": 2, "orders": [{"outboundOrderId": 10, "orderNo": "SO-1"}, {"outboundOrderId": 11, "orderNo": "SO-2"}]}
```

## A16 出荷指示詳細

`GET /api/v1/outbound-orders/{outboundOrderId}`

- 無ければ `404`。倉庫スコープ判定（リソースから）
- レスポンス `200`: OutboundOrder

## A17 出荷指示検索

`GET /api/v1/outbound-orders?warehouseId=1&shipDateFrom=2026-12-10&shipDateTo=2026-12-16&ownerId=1&status=RECEIVED&orderNo=SO-2026&page=1&size=50`

| 項目 | 必須 | ルール |
| --- | --- | --- |
| `warehouseId` | ○ | 範囲 1以上。倉庫スコープ判定の対象 |
| `shipDateFrom` | ○ | 日付 |
| `shipDateTo` | ○ | 日付。`shipDateFrom <= shipDateTo` かつ期間7日以内（違反は `field: shipDateTo`, `OUT_OF_RANGE`） |
| `ownerId` |  | 範囲 1以上 |
| `status` |  | `RECEIVED` / `ALLOCATED` / `SHIPPED` / `CANCELLED` |
| `orderNo` |  | 長さ 1〜30。前方一致 |

- 条件: `requested_ship_date BETWEEN shipDateFrom AND shipDateTo`
- 並び順: `requested_ship_date` 昇順、`priority` 昇順、`outbound_order_id` 昇順

`items` の要素:

```json
{
  "outboundOrderId": 1,
  "warehouseId": 1,
  "ownerId": 1,
  "orderNo": "SO-20261210-000001",
  "requestedShipDate": "2026-12-11",
  "priority": 5,
  "shipToName": "山田 太郎",
  "status": "RECEIVED",
  "lineCount": 3,
  "totalOrderedQty": 12,
  "createdAt": "2026-12-10T01:23:45.678Z"
}
```

## A18 引当

`POST /api/v1/outbound-orders/{outboundOrderId}/allocate`（ボディなし）

方式: **FEFO（期限の近いものから）・全量引当**（1明細でも不足したら何も引き当てない）。

処理（1トランザクション。デッドロックはやり直し対象）:

1. 出荷指示を行ロック付きで取得。無ければ `404`。倉庫スコープ判定
2. `RECEIVED` 以外なら `409 INVALID_STATUS`
3. 明細を取得
4. 候補在庫を **1文で、`inventory_id` の昇順に行ロック** して取得。条件:
   - 倉庫・荷主が出荷指示と一致、`item_id` が明細のどれか
   - `status = AVAILABLE`、`on_hand_qty > allocated_qty`
   - ロケーションが `PICK` または `RESERVE` で `is_active = true`
   - `expiry_date IS NULL` または `expiry_date > requested_ship_date`
5. 明細を `lineNo` 昇順で処理し、商品ごとの候補を次の順に並べて、引当可能数（`on_hand_qty - allocated_qty`）を前から使う
   1. `expiry_date` 昇順（NULLは最後）
   2. `location_type`（`PICK` が先、`RESERVE` が後）
   3. `location_code` 昇順
   4. `inventory_id` 昇順
6. 不足する明細が1つでもあれば **ロールバック** して `409 INSUFFICIENT_STOCK`。`details` は不足した全明細を `{"field":"lines[i].orderedQty","reason":"INSUFFICIENT_STOCK"}`（`i` は `lineNo` 昇順に並べたときの0始まりの位置）
7. 使った在庫を `inventory_id` 昇順で `allocated_qty` 加算（`version` +1）
8. 引当を登録（明細の `lineNo` 昇順 → 上の並び順）。`allocation_id` はこの順で採番される
9. 明細の `allocated_qty = ordered_qty`
10. 出荷指示を `ALLOCATED`、`allocated_at = {now}`、`version` +1

- 引当では受払履歴を作らない（`on_hand_qty` が変わらないため）

レスポンス `200`: OutboundOrder

## A19 出荷確定

`POST /api/v1/outbound-orders/{outboundOrderId}/ship`（ボディなし）

処理（1トランザクション。デッドロックはやり直し対象）:

1. 出荷指示を行ロック付きで取得。無ければ `404`。倉庫スコープ判定
2. `ALLOCATED` 以外なら `409 INVALID_STATUS`
3. 引当を全件取得し、対象在庫を `inventory_id` の昇順で行ロック
4. 引当ごと（`inventory_id` 昇順、同じなら `allocation_id` 昇順）に
   1. 在庫の `on_hand_qty` と `allocated_qty` を減算（`version` +1）
   2. 受払履歴 `SHIP`（`-qty`、`ref_type = OUTBOUND_ORDER`、`ref_id = outboundOrderId`）を登録
5. 明細の `shipped_qty = allocated_qty`
6. 出荷指示を `SHIPPED`、`shipped_at = {now}`、`version` +1

- 数量0になった在庫行は削除しない

レスポンス `200`: OutboundOrder

## A20 出荷指示取消

`POST /api/v1/outbound-orders/{outboundOrderId}/cancel`（ボディなし）

処理（1トランザクション。デッドロックはやり直し対象）:

1. 出荷指示を行ロック付きで取得。無ければ `404`。倉庫スコープ判定
2. `RECEIVED` / `ALLOCATED` 以外なら `409 INVALID_STATUS`
3. `ALLOCATED` の場合
   1. 引当を全件取得し、対象在庫を `inventory_id` の昇順で行ロック
   2. 在庫の `allocated_qty` を減算（`version` +1）
   3. 引当を削除
   4. 明細の `allocated_qty = 0`
4. 出荷指示を `CANCELLED`、`cancelled_at = {now}`、`version` +1

レスポンス `200`: OutboundOrder

## 未決事項

- なし

## 関連

- [03_API共通仕様](03_API共通仕様.md)
- [05_標準SQL](05_標準SQL.md)
