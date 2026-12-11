package contract

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"
	"time"
)

const order2 = `{"outboundOrderId":2,"warehouseId":1,"ownerId":1,"orderNo":"SO-20261210-000002","requestedShipDate":"2026-12-11","priority":3,
"shipTo":{"name":"鈴木 花子","postalCode":"5300001","prefecture":"大阪府","address":"大阪市北区梅田1-1","phone":"06-0000-0000"},
"status":"ALLOCATED","version":1,"lines":[{"outboundOrderLineId":3,"lineNo":1,"itemId":2,"skuCode":"SKU-0000002","itemName":"ボールペン 黒",
"orderedQty":10,"allocatedQty":10,"shippedQty":0,"allocations":[{"allocationId":1,"inventoryId":9,"locationCode":"A-01-01-01","lotNo":null,
"expiryDate":null,"qty":10}]}],"allocatedAt":"2026-12-02T00:00:00.123Z","shippedAt":null,"cancelledAt":null,
"createdAt":"2026-12-01T02:00:00.123Z","updatedAt":"2026-12-02T00:00:00.123Z"}`

func orderBody(orderNo, shipDate, lines string, extra ...string) string {
	b := fmt.Sprintf(`{"warehouseId":1,"ownerId":1,"orderNo":%q,"requestedShipDate":%q,`, orderNo, shipDate)
	for _, e := range extra {
		b += e + ","
	}
	return b + `"shipTo":{"name":"山田 太郎","postalCode":"1000001","prefecture":"東京都","address":"千代田区千代田1-1","phone":"03-0000-0000"},"lines":` + lines + `}`
}

// ---------------------------------------------------------------
// A14 出荷指示登録 → A18 引当 → A19 出荷確定
// ---------------------------------------------------------------

func TestOrderFlow(t *testing.T) {
	reset(t)
	tok := op1(t)

	r := do(t, "POST", "/api/v1/outbound-orders", tok, orderBody("SO-TEST-1", "2026-12-11",
		`[{"lineNo":2,"itemId":3,"orderedQty":82},{"lineNo":1,"itemId":1,"orderedQty":85}]`))
	expect(t, r, 201, `{"outboundOrderId":101,"warehouseId":1,"ownerId":1,"orderNo":"SO-TEST-1","requestedShipDate":"2026-12-11","priority":5,
		"shipTo":{"name":"山田 太郎","postalCode":"1000001","prefecture":"東京都","address":"千代田区千代田1-1","phone":"03-0000-0000"},
		"status":"RECEIVED","version":0,"lines":[
		{"outboundOrderLineId":102,"lineNo":1,"itemId":1,"skuCode":"SKU-0000001","itemName":"国産りんごジュース 1L","orderedQty":85,"allocatedQty":0,"shippedQty":0,"allocations":[]},
		{"outboundOrderLineId":101,"lineNo":2,"itemId":3,"skuCode":"SKU-0000003","itemName":"冷凍ギョウザ 12個入","orderedQty":82,"allocatedQty":0,"shippedQty":0,"allocations":[]}],
		"allocatedAt":null,"shippedAt":null,"cancelledAt":null,"createdAt":"<ts>","updatedAt":"<ts>"}`)

	// FEFO: 期限の昇順（NULL は最後）→ PICK → RESERVE → ロケーションコード → ID。期限切れ・無効・入荷場・HOLD・DAMAGED は使わない
	expect(t, do(t, "POST", "/api/v1/outbound-orders/101/allocate", tok, nil), 200, `{"outboundOrderId":101,"warehouseId":1,"ownerId":1,"orderNo":"SO-TEST-1",
		"requestedShipDate":"2026-12-11","priority":5,
		"shipTo":{"name":"山田 太郎","postalCode":"1000001","prefecture":"東京都","address":"千代田区千代田1-1","phone":"03-0000-0000"},
		"status":"ALLOCATED","version":1,"lines":[
		{"outboundOrderLineId":102,"lineNo":1,"itemId":1,"skuCode":"SKU-0000001","itemName":"国産りんごジュース 1L","orderedQty":85,"allocatedQty":85,"shippedQty":0,"allocations":[
			{"allocationId":101,"inventoryId":3,"locationCode":"A-01-01-02","lotNo":"L20261102","expiryDate":"2027-03-31","qty":30},
			{"allocationId":102,"inventoryId":2,"locationCode":"A-01-01-03","lotNo":"L20261101","expiryDate":"2027-03-31","qty":50},
			{"allocationId":103,"inventoryId":1,"locationCode":"A-01-01-01","lotNo":"L20261201","expiryDate":"2027-06-30","qty":5}]},
		{"outboundOrderLineId":101,"lineNo":2,"itemId":3,"skuCode":"SKU-0000003","itemName":"冷凍ギョウザ 12個入","orderedQty":82,"allocatedQty":82,"shippedQty":0,"allocations":[
			{"allocationId":104,"inventoryId":13,"locationCode":"B-01-01-01","lotNo":null,"expiryDate":"2027-02-28","qty":40},
			{"allocationId":105,"inventoryId":12,"locationCode":"B-01-01-03","lotNo":null,"expiryDate":"2027-02-28","qty":40},
			{"allocationId":106,"inventoryId":14,"locationCode":"A-02-01-01","lotNo":null,"expiryDate":null,"qty":2}]}],
		"allocatedAt":"<ts>","shippedAt":null,"cancelledAt":null,"createdAt":"<ts>","updatedAt":"<ts>"}`)
	for id, want := range map[int]int64{1: 5, 2: 50, 3: 30, 12: 40, 13: 40, 14: 2, 4: 0, 5: 0, 6: 0} {
		if got := queryInt(t, `SELECT allocated_qty FROM inventories WHERE inventory_id = $1`, id); got != want {
			t.Errorf("在庫%d の allocated_qty = %d, want %d", id, got, want)
		}
	}
	if n := queryInt(t, `SELECT count(*) FROM inventory_transactions WHERE txn_id > 100`); n != 0 {
		t.Errorf("引当では受払履歴を作らない: %d件", n)
	}
	expectErr(t, do(t, "POST", "/api/v1/outbound-orders/101/allocate", tok, nil), 409, "INVALID_STATUS")

	// 出荷確定
	r = do(t, "POST", "/api/v1/outbound-orders/101/ship", tok, nil)
	expect(t, r, 200, "")
	if field(t, r.Body, "status") != "SHIPPED" || fmt.Sprint(field(t, r.Body, "version")) != "2" ||
		fmt.Sprint(field(t, r.Body, "lines.1.shippedQty")) != "82" || fmt.Sprint(field(t, r.Body, "lines.1.allocations.2.allocationId")) != "106" ||
		field(t, r.Body, "shippedAt") == nil {
		t.Errorf("出荷確定の結果: %s", r.Body)
	}
	for id, want := range map[int][2]int64{1: {115, 0}, 2: {0, 0}, 3: {0, 0}, 12: {0, 0}, 13: {0, 0}, 14: {3, 0}} {
		var onHand, alloc int64
		_ = dbConn(t).QueryRow(context.Background(), `SELECT on_hand_qty, allocated_qty FROM inventories WHERE inventory_id = $1`, id).Scan(&onHand, &alloc)
		if onHand != want[0] || alloc != want[1] {
			t.Errorf("在庫%d = (%d, %d), want %v", id, onHand, alloc, want)
		}
	}
	if n := queryInt(t, `SELECT count(*) FROM inventory_transactions WHERE txn_type = 'SHIP' AND ref_type = 'OUTBOUND_ORDER' AND ref_id = 101 AND user_id = 2`); n != 6 {
		t.Errorf("SHIP の受払履歴 = %d件", n)
	}
	if n := queryInt(t, `SELECT -sum(qty) FROM inventory_transactions WHERE ref_id = 101 AND txn_type = 'SHIP'`); n != 167 {
		t.Errorf("SHIP の数量 = %d", n)
	}
	expectErr(t, do(t, "POST", "/api/v1/outbound-orders/101/ship", tok, nil), 409, "INVALID_STATUS")
	expectErr(t, do(t, "POST", "/api/v1/outbound-orders/101/cancel", tok, nil), 409, "INVALID_STATUS")
}

func TestAllocateInsufficient(t *testing.T) {
	reset(t)
	tok := op1(t)
	// 出荷指示7: lineNo 1 商品3 ×100（引当可能 85）、lineNo 2 商品1 ×200（ちょうど 200）、lineNo 3 商品2 ×1
	expectErr(t, do(t, "POST", "/api/v1/outbound-orders/7/allocate", tok, nil), 409, "INSUFFICIENT_STOCK", "lines[0].orderedQty:INSUFFICIENT_STOCK")
	if n := queryInt(t, `SELECT sum(allocated_qty) FROM inventories`); n != 10 {
		t.Errorf("ロールバックされていません: allocated_qty 合計 = %d", n)
	}
	if n := queryInt(t, `SELECT count(*) FROM allocations`); n != 2 {
		t.Errorf("allocations = %d件", n)
	}
	expect(t, do(t, "GET", "/api/v1/outbound-orders/7", tok, nil), 200, "")

	// 期限が出荷予定日より後の在庫だけを使う（2026-12-05 の在庫は 12-04 出荷なら使える）
	for i, c := range []struct {
		date   string
		status int
	}{{"2026-12-04", 200}, {"2026-12-05", 409}} {
		r := do(t, "POST", "/api/v1/outbound-orders", tok, orderBody(fmt.Sprintf("SO-EXP-%d", i), c.date, `[{"lineNo":1,"itemId":1,"orderedQty":210}]`))
		id := fmt.Sprint(field(t, r.Body, "outboundOrderId"))
		r = do(t, "POST", "/api/v1/outbound-orders/"+id+"/allocate", tok, nil)
		if r.Status != c.status {
			t.Errorf("%s: status = %d, want %d: %s", c.date, r.Status, c.status, r.Body)
		}
		if c.status == 200 && fmt.Sprint(field(t, r.Body, "lines.0.allocations.0.inventoryId")) != "4" {
			t.Errorf("期限の近い在庫4から引き当てる: %s", r.Body)
		}
	}
}

// ---------------------------------------------------------------
// A14 出荷指示登録（エラー）
// ---------------------------------------------------------------

func TestCreateOrderErrors(t *testing.T) {
	reset(t)
	tok := op1(t)
	post := func(body string) resp { return do(t, "POST", "/api/v1/outbound-orders", tok, body) }
	line := `[{"lineNo":1,"itemId":1,"orderedQty":1}]`

	r := post(orderBody("so-lower-1", "2026-12-11", line, `"priority":9`))
	expect(t, r, 201, "")
	if fmt.Sprint(field(t, r.Body, "priority")) != "9" {
		t.Errorf("priority: %s", r.Body)
	}
	expectErr(t, post(orderBody("SO-20261210-000001", "2026-12-11", line)), 409, "DUPLICATE", "orderNo:DUPLICATE_VALUE")
	expectErr(t, post(orderBody("SO-X", "2026-12-11", `[{"lineNo":1,"itemId":4,"orderedQty":1},{"lineNo":2,"itemId":9,"orderedQty":1},{"lineNo":3,"itemId":5,"orderedQty":1}]`)),
		422, "INVALID_REFERENCE", "lines[0].itemId:INVALID_REFERENCE", "lines[1].itemId:INVALID_REFERENCE")
	expectErr(t, do(t, "POST", "/api/v1/outbound-orders", admin(t), strings.Replace(orderBody("SO-X", "2026-12-11", line), `"warehouseId":1`, `"warehouseId":99`, 1)),
		422, "INVALID_REFERENCE", "warehouseId:INVALID_REFERENCE")
	expectErr(t, post(strings.Replace(orderBody("SO-X", "2026-12-11", line), `"warehouseId":1`, `"warehouseId":2`, 1)), 403, "FORBIDDEN")
	expectErr(t, do(t, "POST", "/api/v1/outbound-orders", viewer(t), `{}`), 403, "FORBIDDEN")

	expectErr(t, post(`{}`), 400, "VALIDATION_ERROR", "lines:REQUIRED", "orderNo:REQUIRED", "ownerId:REQUIRED", "requestedShipDate:REQUIRED",
		"shipTo:REQUIRED", "warehouseId:REQUIRED")
	expectErr(t, post(`{"shipTo":"x"}`), 400, "MALFORMED_JSON")
	expectErr(t, post(`{"warehouseId":1,"ownerId":1,"orderNo":"SO_1","requestedShipDate":"2026-02-29","priority":0,
		"shipTo":{"name":"","postalCode":"100-0001","prefecture":"`+strings.Repeat("県", 11)+`","address":"`+strings.Repeat("所", 201)+`","phone":"03-0000"},
		"lines":[{"lineNo":1,"itemId":1,"orderedQty":0},{"lineNo":1,"itemId":1,"orderedQty":100001},{"lineNo":2,"itemId":1,"orderedQty":100000}]}`),
		400, "VALIDATION_ERROR", "lines[0].orderedQty:OUT_OF_RANGE", "lines[1].itemId:DUPLICATE_VALUE", "lines[1].lineNo:DUPLICATE_VALUE",
		"lines[1].orderedQty:OUT_OF_RANGE", "lines[2].itemId:DUPLICATE_VALUE", "orderNo:INVALID_FORMAT", "priority:OUT_OF_RANGE",
		"requestedShipDate:INVALID_FORMAT", "shipTo.address:TOO_LONG", "shipTo.name:REQUIRED", "shipTo.phone:INVALID_FORMAT",
		"shipTo.postalCode:INVALID_FORMAT", "shipTo.prefecture:TOO_LONG")
	expectErr(t, post(orderBody("SO-"+strings.Repeat("9", 28), "2026-12-11", line, `"priority":10`)), 400, "VALIDATION_ERROR",
		"orderNo:TOO_LONG", "priority:OUT_OF_RANGE")
	many := make([]string, 51)
	for i := range many {
		many[i] = fmt.Sprintf(`{"lineNo":%d,"itemId":%d,"orderedQty":1}`, i+1, 1000+i)
	}
	expectErr(t, post(orderBody("SO-X", "2026-12-11", "["+strings.Join(many, ",")+"]")), 400, "VALIDATION_ERROR", "lines:OUT_OF_RANGE")
	expectErr(t, post(orderBody("SO-X", "2026-12-11", "[]")), 400, "VALIDATION_ERROR", "lines:OUT_OF_RANGE")
}

// ---------------------------------------------------------------
// A15 出荷指示一括登録
// ---------------------------------------------------------------

func TestBulkCreateOrders(t *testing.T) {
	reset(t)
	tok := op1(t)
	bulk := func(orders ...string) resp {
		return do(t, "POST", "/api/v1/outbound-orders/bulk", tok, `{"orders":[`+strings.Join(orders, ",")+`]}`)
	}
	line := `[{"lineNo":1,"itemId":2,"orderedQty":1}]`

	expect(t, bulk(orderBody("SO-B-1", "2026-12-11", line), orderBody("SO-B-2", "2026-12-12", `[{"lineNo":1,"itemId":1,"orderedQty":1},{"lineNo":2,"itemId":3,"orderedQty":2}]`)),
		201, `{"createdCount":2,"orders":[{"outboundOrderId":101,"orderNo":"SO-B-1"},{"outboundOrderId":102,"orderNo":"SO-B-2"}]}`)
	if n := queryInt(t, `SELECT count(*) FROM outbound_order_lines WHERE outbound_order_id IN (101, 102)`); n != 3 {
		t.Errorf("明細 = %d件", n)
	}

	// DB に既にある orderNo は該当する全要素を返す。全件失敗
	expectErr(t, bulk(orderBody("SO-B-3", "2026-12-11", line), orderBody("SO-B-1", "2026-12-11", line), orderBody("SO-20261210-000001", "2026-12-11", line)),
		409, "DUPLICATE", "orders[1].orderNo:DUPLICATE_VALUE", "orders[2].orderNo:DUPLICATE_VALUE")
	if n := queryInt(t, `SELECT count(*) FROM outbound_orders WHERE order_no = 'SO-B-3'`); n != 0 {
		t.Errorf("全件失敗になっていません")
	}
	// リクエスト内の重複（同じ荷主・同じ orderNo）は 2つ目以降
	other := strings.Replace(orderBody("SO-B-9", "2026-12-11", `[{"lineNo":1,"itemId":9,"orderedQty":1}]`), `"ownerId":1`, `"ownerId":2`, 1)
	expectErr(t, bulk(orderBody("SO-B-9", "2026-12-11", line), other, orderBody("SO-B-9", "2026-12-11", line), orderBody("SO-B-9", "2026-12-11", line)),
		400, "VALIDATION_ERROR", "orders[2].orderNo:DUPLICATE_VALUE", "orders[3].orderNo:DUPLICATE_VALUE")
	// 参照
	expectErr(t, do(t, "POST", "/api/v1/outbound-orders/bulk", admin(t), `{"orders":[`+orderBody("SO-B-4", "2026-12-11", line)+`,`+
		strings.Replace(orderBody("SO-B-5", "2026-12-11", `[{"lineNo":1,"itemId":1,"orderedQty":1},{"lineNo":2,"itemId":4,"orderedQty":1}]`), `"warehouseId":1,"ownerId":1`, `"warehouseId":99,"ownerId":99`, 1)+`]}`),
		422, "INVALID_REFERENCE", "orders[1].lines[0].itemId:INVALID_REFERENCE", "orders[1].lines[1].itemId:INVALID_REFERENCE",
		"orders[1].ownerId:INVALID_REFERENCE", "orders[1].warehouseId:INVALID_REFERENCE")
	// 倉庫スコープは全要素で判定
	expectErr(t, bulk(orderBody("SO-B-6", "2026-12-11", line), strings.Replace(orderBody("SO-B-7", "2026-12-11", line), `"warehouseId":1`, `"warehouseId":2`, 1)), 403, "FORBIDDEN")
	// 検証（field の前に orders[i]. を付ける）
	expectErr(t, bulk(orderBody("SO-B-8", "2026-12-11", line), `{"orderNo":"x","lines":[{"lineNo":0}]}`), 400, "VALIDATION_ERROR",
		"orders[1].lines[0].itemId:REQUIRED", "orders[1].lines[0].lineNo:OUT_OF_RANGE", "orders[1].lines[0].orderedQty:REQUIRED",
		"orders[1].ownerId:REQUIRED", "orders[1].requestedShipDate:REQUIRED", "orders[1].shipTo:REQUIRED", "orders[1].warehouseId:REQUIRED")
	expectErr(t, do(t, "POST", "/api/v1/outbound-orders/bulk", tok, `{}`), 400, "VALIDATION_ERROR", "orders:REQUIRED")
	expectErr(t, do(t, "POST", "/api/v1/outbound-orders/bulk", tok, `{"orders":[]}`), 400, "VALIDATION_ERROR", "orders:OUT_OF_RANGE")
	many := make([]string, 101)
	for i := range many {
		many[i] = orderBody(fmt.Sprintf("SO-M-%d", i), "2026-12-11", line)
	}
	expectErr(t, bulk(many...), 400, "VALIDATION_ERROR", "orders:OUT_OF_RANGE")
	expect(t, bulk(many[:100]...), 201, "")
	expectErr(t, do(t, "POST", "/api/v1/outbound-orders/bulk", viewer(t), `{}`), 403, "FORBIDDEN")
}

// ---------------------------------------------------------------
// A16 出荷指示詳細・A17 出荷指示検索
// ---------------------------------------------------------------

func TestGetOrder(t *testing.T) {
	reset(t)
	expect(t, do(t, "GET", "/api/v1/outbound-orders/2", viewer(t), nil), 200, order2)
	r := do(t, "GET", "/api/v1/outbound-orders/3", op1(t), nil)
	expect(t, r, 200, "")
	if field(t, r.Body, "status") != "SHIPPED" || field(t, r.Body, "shippedAt") != "2026-12-03T01:23:45.678Z" ||
		fmt.Sprint(field(t, r.Body, "lines.0.allocations.0.allocationId")) != "2" {
		t.Errorf("出荷済みの指示: %s", r.Body)
	}
	expectErr(t, do(t, "GET", "/api/v1/outbound-orders/2", op2(t), nil), 403, "FORBIDDEN")
	expectErr(t, do(t, "GET", "/api/v1/outbound-orders/9999", op1(t), nil), 404, "NOT_FOUND")
	expectErr(t, do(t, "GET", "/api/v1/outbound-orders/bulk", op1(t), nil), 404, "NOT_FOUND")
}

func TestSearchOrders(t *testing.T) {
	reset(t)
	tok := viewer(t)
	get := func(q string) resp { return do(t, "GET", "/api/v1/outbound-orders?"+q, tok, nil) }
	o2 := `{"outboundOrderId":2,"warehouseId":1,"ownerId":1,"orderNo":"SO-20261210-000002","requestedShipDate":"2026-12-11","priority":3,"shipToName":"鈴木 花子","status":"ALLOCATED","lineCount":1,"totalOrderedQty":10,"createdAt":"2026-12-01T02:00:00.123Z"}`
	o1 := `{"outboundOrderId":1,"warehouseId":1,"ownerId":1,"orderNo":"SO-20261210-000001","requestedShipDate":"2026-12-11","priority":5,"shipToName":"山田 太郎","status":"RECEIVED","lineCount":2,"totalOrderedQty":8,"createdAt":"2026-12-01T01:00:00.123Z"}`
	o7 := `{"outboundOrderId":7,"warehouseId":1,"ownerId":1,"orderNo":"SO-20261211-000003","requestedShipDate":"2026-12-11","priority":5,"shipToName":"渡辺 六郎","status":"RECEIVED","lineCount":3,"totalOrderedQty":301,"createdAt":"2026-12-01T07:00:00.123Z"}`
	o8 := `{"outboundOrderId":8,"warehouseId":1,"ownerId":2,"orderNo":"SO-20261211-000001","requestedShipDate":"2026-12-11","priority":5,"shipToName":"小林 七郎","status":"RECEIVED","lineCount":1,"totalOrderedQty":1,"createdAt":"2026-12-01T08:00:00.123Z"}`
	o4 := `{"outboundOrderId":4,"warehouseId":1,"ownerId":1,"orderNo":"SO-20261212-000001","requestedShipDate":"2026-12-12","priority":1,"shipToName":"高橋 三郎","status":"CANCELLED","lineCount":1,"totalOrderedQty":4,"createdAt":"2026-12-01T04:00:00.123Z"}`
	o6 := `{"outboundOrderId":6,"warehouseId":1,"ownerId":1,"orderNo":"SO-20261217-000001","requestedShipDate":"2026-12-17","priority":9,"shipToName":"伊藤 五郎","status":"RECEIVED","lineCount":1,"totalOrderedQty":1,"createdAt":"2026-12-01T06:00:00.123Z"}`

	// 出荷予定日 → 優先度 → ID の昇順
	expect(t, get("warehouseId=1&shipDateFrom=2026-12-10&shipDateTo=2026-12-16"), 200, page(join(o2, o1, o7, o8, o4), 1, 50, 5))
	expect(t, get("warehouseId=1&shipDateFrom=2026-12-11&shipDateTo=2026-12-17&size=2&page=3"), 200, page(join(o4, o6), 3, 2, 6))
	expect(t, get("warehouseId=1&shipDateFrom=2026-12-10&shipDateTo=2026-12-16&ownerId=2"), 200, page(o8, 1, 50, 1))
	expect(t, get("warehouseId=1&shipDateFrom=2026-12-10&shipDateTo=2026-12-16&status=CANCELLED"), 200, page(o4, 1, 50, 1))
	expect(t, get("warehouseId=1&shipDateFrom=2026-12-10&shipDateTo=2026-12-16&orderNo=SO-20261211"), 200, page(join(o7, o8), 1, 50, 2))
	expect(t, get("warehouseId=1&shipDateFrom=2026-12-10&shipDateTo=2026-12-16&orderNo=SO_2026"), 200, page("", 1, 50, 0))
	expect(t, get("warehouseId=1&shipDateFrom=2026-12-03&shipDateTo=2026-12-03"), 200, "")

	expectErr(t, get("warehouseId=1&shipDateFrom=2026-12-10&shipDateTo=2026-12-17"), 400, "VALIDATION_ERROR", "shipDateTo:OUT_OF_RANGE")
	expectErr(t, get("warehouseId=1&shipDateFrom=2026-12-10&shipDateTo=2026-12-09"), 400, "VALIDATION_ERROR", "shipDateTo:OUT_OF_RANGE")
	expectErr(t, get(""), 400, "VALIDATION_ERROR", "shipDateFrom:REQUIRED", "shipDateTo:REQUIRED", "warehouseId:REQUIRED")
	expectErr(t, get("warehouseId=1&shipDateFrom=2026-12-10&shipDateTo=2026-12-16&ownerId=0&status=NEW&orderNo="+strings.Repeat("S", 31)),
		400, "VALIDATION_ERROR", "orderNo:TOO_LONG", "ownerId:OUT_OF_RANGE", "status:INVALID_FORMAT")
	expectErr(t, do(t, "GET", "/api/v1/outbound-orders?warehouseId=3&shipDateFrom=2026-12-10&shipDateTo=2026-12-16", tok, nil), 403, "FORBIDDEN")
}

// ---------------------------------------------------------------
// A19 出荷確定・A20 出荷指示取消
// ---------------------------------------------------------------

func TestShipAndCancel(t *testing.T) {
	reset(t)
	tok := op1(t)

	r := do(t, "POST", "/api/v1/outbound-orders/2/ship", tok, nil)
	shipped := strings.NewReplacer(`"status":"ALLOCATED","version":1`, `"status":"SHIPPED","version":2`, `"shippedQty":0`, `"shippedQty":10`,
		`"shippedAt":null`, `"shippedAt":"<ts>"`, `"updatedAt":"2026-12-02T00:00:00.123Z"`, `"updatedAt":"<ts>"`).Replace(order2)
	expect(t, r, 200, shipped)
	if n := queryInt(t, `SELECT on_hand_qty * 1000 + allocated_qty FROM inventories WHERE inventory_id = 9`); n != 190000 {
		t.Errorf("在庫9 = %d", n)
	}
	expectErr(t, do(t, "POST", "/api/v1/outbound-orders/1/ship", tok, nil), 409, "INVALID_STATUS")

	reset(t)
	// 引当済みの取消: 引当を消し、在庫の引当数を戻す
	r = do(t, "POST", "/api/v1/outbound-orders/2/cancel", tok, nil)
	cancelled := strings.NewReplacer(`"status":"ALLOCATED","version":1`, `"status":"CANCELLED","version":2`, `"allocatedQty":10`, `"allocatedQty":0`,
		`"cancelledAt":null`, `"cancelledAt":"<ts>"`, `"updatedAt":"2026-12-02T00:00:00.123Z"`, `"updatedAt":"<ts>"`).Replace(order2)
	cancelled = cancelled[:strings.Index(cancelled, `"allocations":[`)] + `"allocations":[]}]` + cancelled[strings.Index(cancelled, `,"allocatedAt"`):]
	expect(t, r, 200, cancelled)
	if n := queryInt(t, `SELECT on_hand_qty * 1000 + allocated_qty FROM inventories WHERE inventory_id = 9`); n != 200000 {
		t.Errorf("在庫9 = %d", n)
	}
	if n := queryInt(t, `SELECT count(*) FROM allocations WHERE outbound_order_line_id = 3`); n != 0 {
		t.Errorf("引当が残っています")
	}
	// 未引当の取消
	r = do(t, "POST", "/api/v1/outbound-orders/1/cancel", tok, nil)
	expect(t, r, 200, "")
	if field(t, r.Body, "status") != "CANCELLED" || fmt.Sprint(field(t, r.Body, "version")) != "1" {
		t.Errorf("取消の結果: %s", r.Body)
	}
	expectErr(t, do(t, "POST", "/api/v1/outbound-orders/1/cancel", tok, nil), 409, "INVALID_STATUS")
	expectErr(t, do(t, "POST", "/api/v1/outbound-orders/3/cancel", tok, nil), 409, "INVALID_STATUS")
	expectErr(t, do(t, "POST", "/api/v1/outbound-orders/1/allocate", tok, nil), 409, "INVALID_STATUS")

	for _, path := range []string{"allocate", "ship", "cancel"} {
		expectErr(t, do(t, "POST", "/api/v1/outbound-orders/9999/"+path, tok, nil), 404, "NOT_FOUND")
		expectErr(t, do(t, "POST", "/api/v1/outbound-orders/x/"+path, tok, nil), 404, "NOT_FOUND")
		expectErr(t, do(t, "POST", "/api/v1/outbound-orders/5/"+path, tok, nil), 403, "FORBIDDEN")
		expectErr(t, do(t, "POST", "/api/v1/outbound-orders/5/"+path, viewer(t), nil), 403, "FORBIDDEN")
	}
	// ボディは無視する
	expectErr(t, do(t, "POST", "/api/v1/outbound-orders/3/ship", tok, `{broken`), 409, "INVALID_STATUS")
}

// ---------------------------------------------------------------
// 同時実行・ロック
// ---------------------------------------------------------------

// 同じ在庫（商品6・100個）に、2個ずつの引当を100並列で行う。成功は50件だけ。
func TestConcurrentAllocation(t *testing.T) {
	reset(t)
	tok := op1(t)
	orders := make([]string, 100)
	for i := range orders {
		orders[i] = orderBody(fmt.Sprintf("SO-C-%03d", i), "2026-12-11", `[{"lineNo":1,"itemId":6,"orderedQty":2}]`)
	}
	expect(t, do(t, "POST", "/api/v1/outbound-orders/bulk", tok, `{"orders":[`+strings.Join(orders, ",")+`]}`), 201, "")

	var (
		wg     sync.WaitGroup
		mu     sync.Mutex
		counts = map[int]int{}
	)
	for i := range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			r := do(t, "POST", fmt.Sprintf("/api/v1/outbound-orders/%d/allocate", 101+i), tok, nil)
			mu.Lock()
			counts[r.Status]++
			mu.Unlock()
			if r.Status == 409 {
				expectErr(t, r, 409, "INSUFFICIENT_STOCK", "lines[0].orderedQty:INSUFFICIENT_STOCK")
			}
		}()
	}
	wg.Wait()
	if counts[200] != 50 || counts[409] != 50 {
		t.Errorf("結果 = %v, want 200:50 409:50", counts)
	}
	if n := queryInt(t, `SELECT allocated_qty FROM inventories WHERE inventory_id = 16`); n != 100 {
		t.Errorf("在庫16 の allocated_qty = %d", n)
	}
	if n := queryInt(t, `SELECT coalesce(sum(qty), 0) FROM allocations WHERE inventory_id = 16`); n != 100 {
		t.Errorf("引当の合計 = %d", n)
	}
}

// 行ロックを取ったまま引当を呼ぶと、lock_timeout（5秒）で 409 LOCK_TIMEOUT。
func TestLockTimeout(t *testing.T) {
	if testing.Short() {
		t.Skip("5秒かかる")
	}
	reset(t)
	ctx := context.Background()
	conn := dbConn(t)
	tx, err := conn.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `SELECT 1 FROM outbound_orders WHERE outbound_order_id = 1 FOR UPDATE`); err != nil {
		t.Fatal(err)
	}
	start := time.Now()
	expectErr(t, do(t, "POST", "/api/v1/outbound-orders/1/allocate", op1(t), nil), 409, "LOCK_TIMEOUT")
	if d := time.Since(start); d < 4*time.Second {
		t.Errorf("lock_timeout より早く返りました: %v", d)
	}
}
