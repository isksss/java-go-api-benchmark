package contract

import (
	"fmt"
	"strings"
	"testing"
)

// ---------------------------------------------------------------
// A11 入荷予定登録
// ---------------------------------------------------------------

func inboundBody(lines string, overrides ...string) string {
	b := map[string]string{
		"warehouseId": "1", "ownerId": "1", "planNo": `"IP-TEST-0001"`, "supplierName": `"テスト食品"`, "plannedDate": `"2026-12-12"`,
	}
	for i := 0; i+1 < len(overrides); i += 2 {
		b[overrides[i]] = overrides[i+1]
	}
	return fmt.Sprintf(`{"warehouseId":%s,"ownerId":%s,"planNo":%s,"supplierName":%s,"plannedDate":%s,"lines":%s}`,
		b["warehouseId"], b["ownerId"], b["planNo"], b["supplierName"], b["plannedDate"], lines)
}

func TestCreateInboundPlan(t *testing.T) {
	reset(t)
	tok := op1(t)
	post := func(body string) resp { return do(t, "POST", "/api/v1/inbound-plans", tok, body) }

	// lines は lineNo の昇順で返す
	expect(t, post(inboundBody(`[{"lineNo":2,"itemId":2,"plannedQty":10},{"lineNo":1,"itemId":1,"lotNo":"L-1a","expiryDate":"2027-01-01","plannedQty":5}]`)),
		201, `{"inboundPlanId":101,"warehouseId":1,"ownerId":1,"planNo":"IP-TEST-0001","supplierName":"テスト食品","plannedDate":"2026-12-12",
		"status":"PLANNED","version":0,"lines":[
		{"inboundPlanLineId":102,"lineNo":1,"itemId":1,"skuCode":"SKU-0000001","lotNo":"L-1a","expiryDate":"2027-01-01","plannedQty":5,"receivedQty":0},
		{"inboundPlanLineId":101,"lineNo":2,"itemId":2,"skuCode":"SKU-0000002","lotNo":null,"expiryDate":null,"plannedQty":10,"receivedQty":0}],
		"createdAt":"<ts>","updatedAt":"<ts>"}`)
	if n := queryInt(t, `SELECT count(*) FROM inbound_plans WHERE inbound_plan_id = 101 AND created_by = 2 AND created_at = updated_at`); n != 1 {
		t.Errorf("created_by / created_at が正しくありません")
	}

	// 重複
	expectErr(t, post(inboundBody(`[{"lineNo":1,"itemId":2,"plannedQty":1}]`, "planNo", `"IP-20261210-0001"`)), 409, "DUPLICATE", "planNo:DUPLICATE_VALUE")

	// 参照（倉庫・荷主・商品をまとめて返す）
	expectErr(t, do(t, "POST", "/api/v1/inbound-plans", admin(t), inboundBody(
		`[{"lineNo":1,"itemId":1,"plannedQty":1},{"lineNo":2,"itemId":9999,"plannedQty":1}]`, "warehouseId", "999", "ownerId", "999")),
		422, "INVALID_REFERENCE", "lines[0].itemId:INVALID_REFERENCE", "lines[1].itemId:INVALID_REFERENCE", "ownerId:INVALID_REFERENCE", "warehouseId:INVALID_REFERENCE")
	// 荷主違い・INACTIVE。INVALID_REFERENCE があればロット・期限の判定はしない
	expectErr(t, post(inboundBody(`[{"lineNo":1,"itemId":9,"plannedQty":1},{"lineNo":2,"itemId":4,"plannedQty":1},{"lineNo":3,"itemId":1,"plannedQty":1}]`)),
		422, "INVALID_REFERENCE", "lines[0].itemId:INVALID_REFERENCE", "lines[1].itemId:INVALID_REFERENCE")
	// ロット・期限の管理区分
	expectErr(t, post(inboundBody(`[{"lineNo":1,"itemId":1,"plannedQty":1},{"lineNo":2,"itemId":2,"lotNo":"L1","expiryDate":"2027-01-01","plannedQty":1},
		{"lineNo":3,"itemId":3,"lotNo":"L1","plannedQty":1},{"lineNo":4,"itemId":5,"lotNo":"L1","plannedQty":1}]`)),
		422, "RULE_VIOLATION", "lines[0].expiryDate:RULE_VIOLATION", "lines[0].lotNo:RULE_VIOLATION", "lines[1].expiryDate:RULE_VIOLATION",
		"lines[1].lotNo:RULE_VIOLATION", "lines[2].expiryDate:RULE_VIOLATION", "lines[2].lotNo:RULE_VIOLATION")
	// 失敗したら何も登録しない
	if n := queryInt(t, `SELECT count(*) FROM inbound_plans`); n != 7 {
		t.Errorf("inbound_plans = %d件", n)
	}

	// 倉庫スコープ・ロール
	expectErr(t, post(inboundBody(`[]`, "warehouseId", "2")), 400, "VALIDATION_ERROR", "lines:OUT_OF_RANGE")
	expectErr(t, post(inboundBody(`[{"lineNo":1,"itemId":1,"plannedQty":1}]`, "warehouseId", "2")), 403, "FORBIDDEN")
	expectErr(t, do(t, "POST", "/api/v1/inbound-plans", viewer(t), inboundBody(`[]`)), 403, "FORBIDDEN")

	// 検証
	expectErr(t, post(`{}`), 400, "VALIDATION_ERROR", "lines:REQUIRED", "ownerId:REQUIRED", "planNo:REQUIRED", "plannedDate:REQUIRED",
		"supplierName:REQUIRED", "warehouseId:REQUIRED")
	expectErr(t, post(inboundBody(`[{"lineNo":1,"itemId":1,"plannedQty":1},{"lineNo":1,"itemId":2,"plannedQty":1},{"lineNo":1,"itemId":3,"plannedQty":1}]`,
		"planNo", `"ip-1"`, "supplierName", `"`+strings.Repeat("あ", 101)+`"`, "plannedDate", `"2026/12/12"`)),
		400, "VALIDATION_ERROR", "lines[1].lineNo:DUPLICATE_VALUE", "lines[2].lineNo:DUPLICATE_VALUE", "planNo:INVALID_FORMAT",
		"plannedDate:INVALID_FORMAT", "supplierName:TOO_LONG")
	expectErr(t, post(inboundBody(`[{"lineNo":0,"itemId":0,"lotNo":"L 1","expiryDate":"x","plannedQty":0},{"lineNo":1000,"lotNo":"`+strings.Repeat("L", 21)+`","plannedQty":1000001},null]`,
		"planNo", `"`+strings.Repeat("P", 21)+`"`)),
		400, "VALIDATION_ERROR", "lines[0].expiryDate:INVALID_FORMAT", "lines[0].itemId:OUT_OF_RANGE", "lines[0].lineNo:OUT_OF_RANGE",
		"lines[0].lotNo:INVALID_FORMAT", "lines[0].plannedQty:OUT_OF_RANGE", "lines[1].itemId:REQUIRED", "lines[1].lineNo:OUT_OF_RANGE",
		"lines[1].lotNo:TOO_LONG", "lines[1].plannedQty:OUT_OF_RANGE", "lines[2].itemId:REQUIRED", "lines[2].lineNo:REQUIRED",
		"lines[2].plannedQty:REQUIRED", "planNo:TOO_LONG")
	many := make([]string, 101)
	for i := range many {
		many[i] = fmt.Sprintf(`{"lineNo":%d,"itemId":2,"plannedQty":1}`, i+1)
	}
	expectErr(t, post(inboundBody("["+strings.Join(many, ",")+"]")), 400, "VALIDATION_ERROR", "lines:OUT_OF_RANGE")
	expect(t, post(inboundBody("["+strings.Join(many[:100], ",")+"]", "planNo", `"IP-TEST-0002"`)), 201, "")
	expectErr(t, post(inboundBody(`{"lineNo":1}`)), 400, "MALFORMED_JSON")
}

// ---------------------------------------------------------------
// A12 入荷実績登録
// ---------------------------------------------------------------

func TestReceive(t *testing.T) {
	reset(t)
	tok := op1(t)
	receive := func(id, body string) resp { return do(t, "POST", "/api/v1/inbound-plans/"+id+"/receipts", tok, body) }

	// 新しい在庫行の作成と、既存の在庫行への加算
	expect(t, receive("1", `{"lines":[{"lineNo":3,"qty":40,"locationCode":"B-01-01-01"},{"lineNo":1,"qty":60,"locationCode":"A-01-01-01"},
		{"lineNo":2,"qty":50,"locationCode":"A-01-01-01"}]}`), 200,
		`{"inboundPlanId":1,"warehouseId":1,"ownerId":1,"planNo":"IP-20261210-0001","supplierName":"東日本食品株式会社","plannedDate":"2026-12-10",
		"status":"RECEIVING","version":1,"lines":[
		{"inboundPlanLineId":1,"lineNo":1,"itemId":1,"skuCode":"SKU-0000001","lotNo":"L20261210","expiryDate":"2027-12-31","plannedQty":100,"receivedQty":60},
		{"inboundPlanLineId":2,"lineNo":2,"itemId":2,"skuCode":"SKU-0000002","lotNo":null,"expiryDate":null,"plannedQty":50,"receivedQty":50},
		{"inboundPlanLineId":3,"lineNo":3,"itemId":3,"skuCode":"SKU-0000003","lotNo":null,"expiryDate":"2027-02-28","plannedQty":40,"receivedQty":40}],
		"createdAt":"2026-12-01T00:00:00.123Z","updatedAt":"<ts>"}`)
	checks := map[string]int64{
		`SELECT on_hand_qty FROM inventories WHERE inventory_id = 9`:  250,
		`SELECT on_hand_qty FROM inventories WHERE inventory_id = 13`: 80,
		`SELECT version FROM inventories WHERE inventory_id = 13`:     1,
		`SELECT on_hand_qty FROM inventories WHERE location_id = 1 AND item_id = 1 AND lot_no = 'L20261210' AND expiry_date = '2027-12-31' AND status = 'AVAILABLE'`: 60,
		`SELECT count(*) FROM inventory_transactions WHERE txn_type = 'RECEIVE' AND ref_type = 'INBOUND_PLAN' AND ref_id = 1 AND user_id = 2`:                      3,
		`SELECT sum(qty) FROM inventory_transactions WHERE ref_id = 1 AND txn_type = 'RECEIVE'`:                                                                    150,
	}
	for sql, want := range checks {
		if got := queryInt(t, sql); got != want {
			t.Errorf("%s = %d, want %d", sql, got, want)
		}
	}

	// 予定数を超える
	expectErr(t, receive("1", `{"lines":[{"lineNo":1,"qty":41,"locationCode":"A-01-01-01"},{"lineNo":2,"qty":1,"locationCode":"A-01-01-01"}]}`),
		422, "RULE_VIOLATION", "lines[0].qty:RULE_VIOLATION", "lines[1].qty:RULE_VIOLATION")
	// 残りを入れると COMPLETED
	r := receive("1", `{"lines":[{"lineNo":1,"qty":40,"locationCode":"A-01-01-01"}]}`)
	expect(t, r, 200, "")
	if field(t, r.Body, "status") != "COMPLETED" || fmt.Sprint(field(t, r.Body, "version")) != "2" {
		t.Errorf("status/version: %s", r.Body)
	}
	expectErr(t, receive("1", `{"lines":[{"lineNo":1,"qty":1,"locationCode":"A-01-01-01"}]}`), 409, "INVALID_STATUS")
	expectErr(t, receive("2", `{"lines":[{"lineNo":1,"qty":1,"locationCode":"A-01-01-01"}]}`), 409, "INVALID_STATUS")
	expectErr(t, receive("6", `{"lines":[{"lineNo":1,"qty":1,"locationCode":"A-01-01-01"}]}`), 409, "INVALID_STATUS")

	// 参照（明細とロケーションをまとめて返す）。無効・他倉庫のロケーションは参照エラー
	expectErr(t, receive("3", `{"lines":[{"lineNo":9,"qty":1,"locationCode":"A-01-01-01"},{"lineNo":1,"qty":1,"locationCode":"A-01-03-01"},
		{"lineNo":2,"qty":1,"locationCode":"Z-99"}]}`), 422, "INVALID_REFERENCE",
		"lines[0].lineNo:INVALID_REFERENCE", "lines[1].locationCode:INVALID_REFERENCE", "lines[2].locationCode:INVALID_REFERENCE")
	// 参照エラーがあれば数量の判定はしない
	expectErr(t, receive("3", `{"lines":[{"lineNo":1,"qty":6,"locationCode":"A-01-01-01"},{"lineNo":9,"qty":1,"locationCode":"A-01-01-01"}]}`),
		422, "INVALID_REFERENCE", "lines[1].lineNo:INVALID_REFERENCE")
	expectErr(t, receive("3", `{"lines":[{"lineNo":1,"qty":6,"locationCode":"A-01-01-01"}]}`), 422, "RULE_VIOLATION", "lines[0].qty:RULE_VIOLATION")

	expectErr(t, receive("9999", `{"lines":[{"lineNo":1,"qty":1,"locationCode":"A"}]}`), 404, "NOT_FOUND")
	expectErr(t, receive("abc", `{"lines":[{"lineNo":1,"qty":1,"locationCode":"A"}]}`), 404, "NOT_FOUND")
	expectErr(t, receive("9999", `{}`), 400, "VALIDATION_ERROR", "lines:REQUIRED")
	expectErr(t, receive("5", `{"lines":[{"lineNo":1,"qty":1,"locationCode":"A-01-01-01"}]}`), 403, "FORBIDDEN")
	expectErr(t, do(t, "POST", "/api/v1/inbound-plans/1/receipts", viewer(t), `{}`), 403, "FORBIDDEN")
	expectErr(t, receive("3", `{"lines":[{"lineNo":1,"qty":0,"locationCode":""},{"lineNo":1,"qty":1000001,"locationCode":"`+strings.Repeat("A", 21)+`"}]}`),
		400, "VALIDATION_ERROR", "lines[0].locationCode:REQUIRED", "lines[0].qty:OUT_OF_RANGE", "lines[1].lineNo:DUPLICATE_VALUE",
		"lines[1].locationCode:TOO_LONG", "lines[1].qty:OUT_OF_RANGE")
	expectErr(t, receive("3", `{"lines":[]}`), 400, "VALIDATION_ERROR", "lines:OUT_OF_RANGE")
}
