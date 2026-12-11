package contract

import (
	"fmt"
	"strings"
	"testing"
)

func inv(id, wh, locID int, locCode string, owner, item int, sku, name, lot, exp, status string, onHand, alloc int, updated string) string {
	q := func(s string) string {
		if s == "" {
			return "null"
		}
		return `"` + s + `"`
	}
	return fmt.Sprintf(`{"inventoryId":%d,"warehouseId":%d,"locationId":%d,"locationCode":"%s","ownerId":%d,"itemId":%d,
		"skuCode":"%s","itemName":"%s","lotNo":%s,"expiryDate":%s,"status":"%s","onHandQty":%d,"allocatedQty":%d,
		"availableQty":%d,"updatedAt":%s}`, id, wh, locID, locCode, owner, item, sku, name, q(lot), q(exp), status,
		onHand, alloc, onHand-alloc, q(updated))
}

const (
	t0      = "2026-11-01T00:00:00.123Z"
	apple   = "国産りんごジュース 1L"
	pen     = "ボールペン 黒"
	gyoza   = "冷凍ギョウザ 12個入"
	skuApl  = "SKU-0000001"
	skuPen  = "SKU-0000002"
	skuGyo  = "SKU-0000003"
	anyTime = "<ts>"
)

var (
	inv1  = inv(1, 1, 1, "A-01-01-01", 1, 1, skuApl, apple, "L20261201", "2027-06-30", "AVAILABLE", 120, 0, t0)
	inv2  = inv(2, 1, 3, "A-01-01-03", 1, 1, skuApl, apple, "L20261101", "2027-03-31", "AVAILABLE", 50, 0, t0)
	inv3  = inv(3, 1, 2, "A-01-01-02", 1, 1, skuApl, apple, "L20261102", "2027-03-31", "AVAILABLE", 30, 0, t0)
	inv4  = inv(4, 1, 4, "A-01-02-01", 1, 1, skuApl, apple, "L20261001", "2026-12-05", "AVAILABLE", 10, 0, t0)
	inv5  = inv(5, 1, 8, "A-01-03-01", 1, 1, skuApl, apple, "L20260901", "2027-01-31", "AVAILABLE", 100, 0, t0)
	inv6  = inv(6, 1, 6, "A-25-01-01", 1, 1, skuApl, apple, "L20260902", "2027-01-15", "AVAILABLE", 100, 0, t0)
	inv7  = inv(7, 1, 1, "A-01-01-01", 1, 1, skuApl, apple, "L20261201", "2027-06-30", "HOLD", 20, 0, t0)
	inv8  = inv(8, 1, 5, "A-01-02-03", 1, 1, skuApl, apple, "L20261201", "2027-06-30", "DAMAGED", 10, 0, t0)
	inv9  = inv(9, 1, 1, "A-01-01-01", 1, 2, skuPen, pen, "", "", "AVAILABLE", 200, 10, "2026-11-02T00:00:00.123Z")
	inv10 = inv(10, 1, 4, "A-01-02-01", 1, 2, skuPen, pen, "", "", "AVAILABLE", 0, 0, t0)
	inv11 = inv(11, 1, 3, "A-01-01-03", 1, 2, skuPen, pen, "", "", "AVAILABLE", 300, 0, t0)
)

func join(s ...string) string { return strings.Join(s, ",") }

// ---------------------------------------------------------------
// A08 在庫照会
// ---------------------------------------------------------------

func TestSearchInventories(t *testing.T) {
	reset(t)
	tok := viewer(t)
	get := func(q string) resp { return do(t, "GET", "/api/v1/inventories?"+q, tok, nil) }

	// location_code → inventory_id の昇順
	expect(t, get("warehouseId=1&itemId=1"), 200, page(join(inv1, inv7, inv3, inv2, inv4, inv8, inv5, inv6), 1, 50, 8))
	// 数量0の行は既定では除く
	expect(t, get("warehouseId=1&itemId=2"), 200, page(join(inv9, inv11), 1, 50, 2))
	expect(t, get("warehouseId=1&itemId=2&includeZero=true"), 200, page(join(inv9, inv11, inv10), 1, 50, 3))
	expect(t, get("warehouseId=1&itemId=2&includeZero=false"), 200, page(join(inv9, inv11), 1, 50, 2))
	// ロケーションの前方一致・ロット・ステータス・期限
	expect(t, get("warehouseId=1&ownerId=1&locationCode=A-01-01-0&itemId=1"), 200, page(join(inv1, inv7, inv3, inv2), 1, 50, 4))
	expect(t, get("warehouseId=1&locationCode=A-01-02"), 200, page(join(inv4, inv8), 1, 50, 2))
	expect(t, get("warehouseId=1&ownerId=1&lotNo=L20261201"), 200, page(join(inv1, inv7, inv8), 1, 50, 3))
	expect(t, get("warehouseId=1&ownerId=1&status=HOLD"), 200, page(inv7, 1, 50, 1))
	expect(t, get("warehouseId=1&itemId=1&expiryBefore=2027-01-31"), 200, page(join(inv4, inv6), 1, 50, 2))
	// LIKE の特殊文字はエスケープする
	expect(t, get("warehouseId=1&locationCode=%25"), 200, page("", 1, 50, 0))
	expect(t, get("warehouseId=1&locationCode=A_01"), 200, page("", 1, 50, 0))
	// ページング
	expect(t, get("warehouseId=1&itemId=1&size=3&page=3"), 200, page(join(inv5, inv6), 3, 3, 8))
	expect(t, get("warehouseId=1&itemId=1&size=3&page=4"), 200, page("", 4, 3, 8))
	expect(t, get("warehouseId=2&itemId=2"), 200, page("", 1, 50, 0))

	// 倉庫スコープ
	expectErr(t, do(t, "GET", "/api/v1/inventories?warehouseId=2&itemId=1", op1(t), nil), 403, "FORBIDDEN")
	expect(t, do(t, "GET", "/api/v1/inventories?warehouseId=3&itemId=2", admin(t), nil), 200, page(
		inv(20, 3, 13, "A-01-01-01", 1, 2, skuPen, pen, "", "", "AVAILABLE", 50, 0, t0), 1, 50, 1))

	// 検証
	expectErr(t, get(""), 400, "VALIDATION_ERROR", "itemId,locationCode,ownerId:REQUIRED_ONE_OF", "warehouseId:REQUIRED")
	expectErr(t, get("warehouseId=1&lotNo=L1"), 400, "VALIDATION_ERROR", "itemId,locationCode,ownerId:REQUIRED_ONE_OF")
	expectErr(t, get("warehouseId=0&ownerId=x&itemId=-1&locationCode="+strings.Repeat("A", 21)+"&lotNo="+strings.Repeat("L", 21)),
		400, "VALIDATION_ERROR", "itemId:OUT_OF_RANGE", "locationCode:TOO_LONG", "lotNo:TOO_LONG", "ownerId:INVALID_FORMAT", "warehouseId:OUT_OF_RANGE")
	expectErr(t, get("warehouseId=1&itemId=1&status=GOOD&expiryBefore=2027-02-30&includeZero=yes"), 400, "VALIDATION_ERROR",
		"expiryBefore:INVALID_FORMAT", "includeZero:INVALID_FORMAT", "status:INVALID_FORMAT")
	expectErr(t, get("warehouseId=1&itemId=1&expiryBefore=2027-1-1"), 400, "VALIDATION_ERROR", "expiryBefore:INVALID_FORMAT")
}

// ---------------------------------------------------------------
// A09 在庫サマリ
// ---------------------------------------------------------------

func TestInventorySummary(t *testing.T) {
	reset(t)
	tok := viewer(t)
	get := func(q string) resp { return do(t, "GET", "/api/v1/inventories/summary?"+q, tok, nil) }
	s1 := `{"itemId":1,"skuCode":"SKU-0000001","itemName":"国産りんごジュース 1L","onHandQty":440,"allocatedQty":0,"availableQty":410,
		"holdQty":20,"damagedQty":10,"locationCount":7,"nearestExpiryDate":"2026-12-05"}`
	s2 := `{"itemId":2,"skuCode":"SKU-0000002","itemName":"ボールペン 黒","onHandQty":500,"allocatedQty":10,"availableQty":490,
		"holdQty":0,"damagedQty":0,"locationCount":2,"nearestExpiryDate":null}`
	s3 := `{"itemId":3,"skuCode":"SKU-0000003","itemName":"冷凍ギョウザ 12個入","onHandQty":85,"allocatedQty":0,"availableQty":85,
		"holdQty":0,"damagedQty":0,"locationCount":3,"nearestExpiryDate":"2027-02-28"}`
	s5 := `{"itemId":5,"skuCode":"SKU-0000005","itemName":"ロット管理 洗剤","onHandQty":5,"allocatedQty":0,"availableQty":5,
		"holdQty":0,"damagedQty":0,"locationCount":1,"nearestExpiryDate":null}`
	s6 := `{"itemId":6,"skuCode":"SKU-0000006","itemName":"同時引当テスト用 水 2L","onHandQty":100,"allocatedQty":0,"availableQty":100,
		"holdQty":0,"damagedQty":0,"locationCount":1,"nearestExpiryDate":null}`
	expect(t, get("warehouseId=1&ownerId=1"), 200, page(join(s1, s2, s3, s5, s6), 1, 50, 5))
	expect(t, get("warehouseId=1&ownerId=1&size=2&page=3"), 200, page(s6, 3, 2, 5))
	expect(t, get("warehouseId=1&ownerId=1&size=2&page=4"), 200, page("", 4, 2, 5))
	expect(t, get("warehouseId=1&ownerId=2"), 200, page("", 1, 50, 0))
	// HOLD だけの商品は availableQty 0
	expect(t, get("warehouseId=2&ownerId=2"), 200, page(join(
		`{"itemId":9,"skuCode":"SKU-0000001","itemName":"ティッシュ 5箱","onHandQty":100,"allocatedQty":0,"availableQty":100,"holdQty":0,"damagedQty":0,"locationCount":1,"nearestExpiryDate":null}`,
		`{"itemId":10,"skuCode":"SKU-0000010","itemName":"トイレットペーパー 12R","onHandQty":30,"allocatedQty":0,"availableQty":0,"holdQty":30,"damagedQty":0,"locationCount":1,"nearestExpiryDate":null}`,
	), 1, 50, 2))

	expectErr(t, do(t, "GET", "/api/v1/inventories/summary?warehouseId=3&ownerId=1", tok, nil), 403, "FORBIDDEN")
	expectErr(t, get(""), 400, "VALIDATION_ERROR", "ownerId:REQUIRED", "warehouseId:REQUIRED")
	expectErr(t, get("warehouseId=a&ownerId=0"), 400, "VALIDATION_ERROR", "ownerId:OUT_OF_RANGE", "warehouseId:INVALID_FORMAT")
}

// ---------------------------------------------------------------
// A10 受払履歴
// ---------------------------------------------------------------

func txn(id int, typ string, qty int, loc, lot, exp, refType, refID string, user int, at string) string {
	q := func(s string) string {
		if s == "" {
			return "null"
		}
		return `"` + s + `"`
	}
	if refID == "" {
		refID = "null"
	}
	return fmt.Sprintf(`{"txnId":%d,"txnType":"%s","qty":%d,"locationCode":"%s","lotNo":%s,"expiryDate":%s,"refType":%s,"refId":%s,"userId":%d,"occurredAt":"%s"}`,
		id, typ, qty, loc, q(lot), q(exp), q(refType), refID, user, at)
}

func TestTransactions(t *testing.T) {
	reset(t)
	tok := viewer(t)
	get := func(item, q string) resp { return do(t, "GET", "/api/v1/items/"+item+"/transactions?"+q, tok, nil) }

	x2 := txn(2, "RECEIVE", 30, "A-01-01-01", "L20261201", "2027-06-30", "INBOUND_PLAN", "2", 2, "2026-11-30T15:00:00.000Z")
	x3 := txn(3, "SHIP", -3, "A-01-01-01", "L20261201", "2027-06-30", "OUTBOUND_ORDER", "3", 2, "2026-12-03T01:23:45.678Z")
	x4 := txn(4, "MOVE_OUT", -5, "A-01-01-01", "L20261201", "2027-06-30", "INVENTORY_MOVE", "", 2, "2026-12-03T01:23:45.678Z")
	x5 := txn(5, "MOVE_IN", 5, "A-01-01-03", "L20261101", "2027-03-31", "INVENTORY_MOVE", "", 2, "2026-12-03T01:23:45.678Z")
	x6 := txn(6, "ADJUST", -2, "A-01-01-01", "L20261201", "2027-06-30", "ADJUST", "", 1, "2026-12-10T14:59:59.999Z")
	x7 := txn(7, "ADJUST", 1, "A-01-01-01", "L20261201", "2027-06-30", "", "", 1, "2026-12-10T15:00:00.000Z")

	// 日付は日本時間。occurred_at 降順 → txn_id 降順
	expect(t, get("1", "warehouseId=1&from=2026-12-01&to=2026-12-10"), 200, page(join(x6, x5, x4, x3, x2), 1, 50, 5))
	expect(t, get("1", "warehouseId=1&from=2026-12-11&to=2026-12-11"), 200, page(x7, 1, 50, 1))
	expect(t, get("1", "warehouseId=1&from=2026-12-01&to=2026-12-31&size=2&page=3"), 200, page(join(x3, x2), 3, 2, 6))
	expect(t, get("1", "warehouseId=2&from=2026-12-01&to=2026-12-31"), 200, page(
		txn(8, "RECEIVE", 25, "A-01-01-01", "L20261101", "2027-01-31", "INBOUND_PLAN", "4", 3, "2026-12-02T00:00:00.000Z"), 1, 50, 1))
	expect(t, get("2", "warehouseId=1&from=2026-12-01&to=2026-12-31"), 200, page("", 1, 50, 0))

	// 期間: 31日まで
	expect(t, get("1", "warehouseId=1&from=2026-11-01&to=2026-12-01"), 200, "")
	expectErr(t, get("1", "warehouseId=1&from=2026-11-01&to=2026-12-02"), 400, "VALIDATION_ERROR", "to:OUT_OF_RANGE")
	expectErr(t, get("1", "warehouseId=1&from=2026-12-02&to=2026-12-01"), 400, "VALIDATION_ERROR", "to:OUT_OF_RANGE")
	expectErr(t, get("1", ""), 400, "VALIDATION_ERROR", "from:REQUIRED", "to:REQUIRED", "warehouseId:REQUIRED")
	expectErr(t, get("1", "warehouseId=1&from=20261201&to=2026-12-32"), 400, "VALIDATION_ERROR", "from:INVALID_FORMAT", "to:INVALID_FORMAT")

	expectErr(t, get("9999", "warehouseId=1&from=2026-12-01&to=2026-12-02"), 404, "NOT_FOUND")
	expectErr(t, get("x", "warehouseId=1&from=2026-12-01&to=2026-12-02"), 404, "NOT_FOUND")
	expectErr(t, do(t, "GET", "/api/v1/items/1/transactions?warehouseId=2&from=2026-12-01&to=2026-12-02", op1(t), nil), 403, "FORBIDDEN")
}

// ---------------------------------------------------------------
// A13 ロケーション移動
// ---------------------------------------------------------------

func TestMove(t *testing.T) {
	reset(t)
	tok := op1(t)
	move := func(body string) resp { return do(t, "POST", "/api/v1/inventory-moves", tok, body) }

	// 移動先の在庫行が無ければ作る
	expect(t, move(`{"inventoryId":1,"toLocationCode":"A-02-01-01","qty":10}`), 200, fmt.Sprintf(`{"from":%s,"to":%s}`,
		inv(1, 1, 1, "A-01-01-01", 1, 1, skuApl, apple, "L20261201", "2027-06-30", "AVAILABLE", 110, 0, anyTime),
		inv(101, 1, 14, "A-02-01-01", 1, 1, skuApl, apple, "L20261201", "2027-06-30", "AVAILABLE", 10, 0, anyTime)))
	// 既存の在庫行に足す（ステータスも同じ行へ）
	expect(t, move(`{"inventoryId":7,"toLocationCode":"A-02-01-01","qty":20}`), 200, fmt.Sprintf(`{"from":%s,"to":%s}`,
		inv(7, 1, 1, "A-01-01-01", 1, 1, skuApl, apple, "L20261201", "2027-06-30", "HOLD", 0, 0, anyTime),
		inv(102, 1, 14, "A-02-01-01", 1, 1, skuApl, apple, "L20261201", "2027-06-30", "HOLD", 20, 0, anyTime)))
	expect(t, move(`{"inventoryId":11,"toLocationCode":"A-01-01-01","qty":5}`), 200, fmt.Sprintf(`{"from":%s,"to":%s}`,
		inv(11, 1, 3, "A-01-01-03", 1, 2, skuPen, pen, "", "", "AVAILABLE", 295, 0, anyTime),
		inv(9, 1, 1, "A-01-01-01", 1, 2, skuPen, pen, "", "", "AVAILABLE", 205, 10, anyTime)))
	// 受払履歴を2件
	if n := queryInt(t, `SELECT count(*) FROM inventory_transactions WHERE txn_id > 100 AND ref_type = 'INVENTORY_MOVE' AND ref_id IS NULL AND user_id = 2`); n != 6 {
		t.Errorf("受払履歴 = %d件", n)
	}
	if n := queryInt(t, `SELECT sum(qty) FROM inventory_transactions WHERE txn_id > 100 AND inventory_id = 9 AND txn_type = 'MOVE_IN'`); n != 5 {
		t.Errorf("MOVE_IN = %d", n)
	}

	// 引当済みは動かせない（在庫9: 205 - 10 = 195）
	expectErr(t, move(`{"inventoryId":9,"toLocationCode":"A-01-01-03","qty":196}`), 409, "INSUFFICIENT_STOCK", "qty:INSUFFICIENT_STOCK")
	expect(t, move(`{"inventoryId":9,"toLocationCode":"A-01-01-03","qty":195}`), 200, "")

	expectErr(t, move(`{"inventoryId":9999,"toLocationCode":"A-01-01-03","qty":1}`), 422, "INVALID_REFERENCE", "inventoryId:INVALID_REFERENCE")
	expectErr(t, move(`{"inventoryId":1,"toLocationCode":"A-01-03-01","qty":1}`), 422, "INVALID_REFERENCE", "toLocationCode:INVALID_REFERENCE")
	expectErr(t, move(`{"inventoryId":1,"toLocationCode":"Z-99-99-99","qty":1}`), 422, "INVALID_REFERENCE", "toLocationCode:INVALID_REFERENCE")
	expectErr(t, move(`{"inventoryId":1,"toLocationCode":"A-01-01-01","qty":1}`), 422, "RULE_VIOLATION", "toLocationCode:RULE_VIOLATION")
	// 移動先は移動元と同じ倉庫だけ
	expectErr(t, do(t, "POST", "/api/v1/inventory-moves", admin(t), `{"inventoryId":17,"toLocationCode":"B-01-01-01","qty":1}`),
		422, "INVALID_REFERENCE", "toLocationCode:INVALID_REFERENCE")
	// 参照チェック（422）は倉庫スコープ（403）より先、倉庫スコープは移動先の判定より先
	expectErr(t, move(`{"inventoryId":17,"toLocationCode":"Z-99-99-99","qty":1}`), 403, "FORBIDDEN")
	expectErr(t, do(t, "POST", "/api/v1/inventory-moves", viewer(t), `{}`), 403, "FORBIDDEN")

	expectErr(t, move(`{}`), 400, "VALIDATION_ERROR", "inventoryId:REQUIRED", "qty:REQUIRED", "toLocationCode:REQUIRED")
	expectErr(t, move(`{"inventoryId":0,"toLocationCode":"`+strings.Repeat("A", 21)+`","qty":1000001}`), 400, "VALIDATION_ERROR",
		"inventoryId:OUT_OF_RANGE", "qty:OUT_OF_RANGE", "toLocationCode:TOO_LONG")
	expectErr(t, move(`{"inventoryId":1,"toLocationCode":"A-02-01-01","qty":0}`), 400, "VALIDATION_ERROR", "qty:OUT_OF_RANGE")
}
