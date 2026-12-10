package contract

import (
	"fmt"
	"net/url"
	"strings"
	"testing"
)

const item1 = `{"itemId":1,"ownerId":1,"skuCode":"SKU-0000001","itemName":"国産りんごジュース 1L","janCode":"4900000000001",
"categoryCode":"FOOD01","unitPrice":"298.00","weightG":1080,"lotManaged":true,"expiryManaged":true,"status":"ACTIVE",
"version":0,"createdAt":"2026-11-01T00:00:00.123Z","updatedAt":"2026-11-01T00:00:00.123Z"}`

const item2 = `{"itemId":2,"ownerId":1,"skuCode":"SKU-0000002","itemName":"ボールペン 黒","janCode":null,
"categoryCode":"DAILY01","unitPrice":"120.00","weightG":10,"lotManaged":false,"expiryManaged":false,"status":"ACTIVE",
"version":0,"createdAt":"2026-11-01T00:00:00.123Z","updatedAt":"2026-11-01T00:00:00.123Z"}`

const item4 = `{"itemId":4,"ownerId":1,"skuCode":"SKU-0000004","itemName":"廃番 りんごジャム","janCode":null,
"categoryCode":"FOOD01","unitPrice":"500.00","weightG":250,"lotManaged":false,"expiryManaged":false,"status":"INACTIVE",
"version":3,"createdAt":"2026-11-01T00:00:00.123Z","updatedAt":"2026-11-05T00:00:00.999Z"}`

const item7 = `{"itemId":7,"ownerId":1,"skuCode":"SKU-0001001","itemName":"割引50%_セール品\\りんご","janCode":null,
"categoryCode":"FOOD01","unitPrice":"0.00","weightG":0,"lotManaged":false,"expiryManaged":false,"status":"ACTIVE",
"version":0,"createdAt":"2026-11-01T00:00:00.123Z","updatedAt":"2026-11-01T00:00:00.123Z"}`

const item8 = `{"itemId":8,"ownerId":1,"skuCode":"SKU-0001002","itemName":"割引500円 セール品","janCode":null,
"categoryCode":"FOOD01","unitPrice":"9999999999.99","weightG":1000000,"lotManaged":false,"expiryManaged":false,"status":"ACTIVE",
"version":0,"createdAt":"2026-11-01T00:00:00.123Z","updatedAt":"2026-11-01T00:00:00.123Z"}`

func page(items string, page, size, total int) string {
	return fmt.Sprintf(`{"items":[%s],"page":%d,"size":%d,"totalCount":%d}`, items, page, size, total)
}

// ---------------------------------------------------------------
// A04 商品詳細
// ---------------------------------------------------------------

func TestGetItem(t *testing.T) {
	reset(t)
	expect(t, do(t, "GET", "/api/v1/items/1", viewer(t), nil), 200, item1)
	expect(t, do(t, "GET", "/api/v1/items/2", op2(t), nil), 200, item2) // 商品は倉庫スコープの対象外
	expect(t, do(t, "GET", "/api/v1/items/4", admin(t), nil), 200, item4)
	for _, id := range []string{"9999", "0", "-1", "abc", "1.0", "99999999999999999999"} {
		expectErr(t, do(t, "GET", "/api/v1/items/"+id, viewer(t), nil), 404, "NOT_FOUND")
	}
}

// ---------------------------------------------------------------
// A05 商品検索
// ---------------------------------------------------------------

func TestSearchItems(t *testing.T) {
	reset(t)
	tok := viewer(t)
	get := func(q string) resp { return do(t, "GET", "/api/v1/items?"+q, tok, nil) }

	expect(t, get("ownerId=1&keyword=SKU-000000&size=2"), 200, page(item1+","+item2, 1, 2, 6))
	// sku_code の前方一致（部分一致はしない）
	expect(t, get("ownerId=1&keyword=0001001"), 200, page("", 1, 50, 0))
	// item_name の部分一致。% _ \ はエスケープする
	expect(t, get("ownerId=1&keyword="+url.QueryEscape("割引50%")), 200, page(item7, 1, 50, 1))
	expect(t, get("ownerId=1&keyword="+url.QueryEscape("_")), 200, page(item7, 1, 50, 1))
	expect(t, get("ownerId=1&keyword="+url.QueryEscape(`\`)), 200, page(item7, 1, 50, 1))
	expect(t, get("ownerId=1&keyword="+url.QueryEscape("割引5")), 200, page(item7+","+item8, 1, 50, 2))
	// 大文字小文字を区別する
	expect(t, get("ownerId=1&keyword=sku"), 200, page("", 1, 50, 0))
	expect(t, get("ownerId=1&status=INACTIVE"), 200, page(item4, 1, 50, 1))
	// 存在しない荷主は 0件
	expect(t, get("ownerId=999"), 200, page("", 1, 50, 0))
	// ページング: 最終ページ、範囲外のページ
	expect(t, get("ownerId=1&size=3&page=3"), 200, page(item7+","+item8, 3, 3, 8))
	expect(t, get("ownerId=1&size=3&page=4"), 200, page("", 4, 3, 8))
	expect(t, get("ownerId=1&size=200&page=10000"), 200, page("", 10000, 200, 8))

	// 検証
	expectErr(t, get(""), 400, "VALIDATION_ERROR", "ownerId:REQUIRED")
	expectErr(t, get("ownerId="), 400, "VALIDATION_ERROR", "ownerId:REQUIRED")
	expectErr(t, get("ownerId=abc"), 400, "VALIDATION_ERROR", "ownerId:INVALID_FORMAT")
	expectErr(t, get("ownerId=1.0"), 400, "VALIDATION_ERROR", "ownerId:INVALID_FORMAT")
	expectErr(t, get("ownerId=0"), 400, "VALIDATION_ERROR", "ownerId:OUT_OF_RANGE")
	expectErr(t, get("ownerId=1&keyword="+url.QueryEscape(strings.Repeat("あ", 51))), 400, "VALIDATION_ERROR", "keyword:TOO_LONG")
	expect(t, get("ownerId=1&keyword="+url.QueryEscape(strings.Repeat("あ", 50))), 200, page("", 1, 50, 0))
	expectErr(t, get("ownerId=1&keyword="), 400, "VALIDATION_ERROR", "keyword:REQUIRED")
	expectErr(t, get("ownerId=1&status=active"), 400, "VALIDATION_ERROR", "status:INVALID_FORMAT")
	expectErr(t, get("ownerId=1&page=0&size=0"), 400, "VALIDATION_ERROR", "page:OUT_OF_RANGE", "size:OUT_OF_RANGE")
	expectErr(t, get("ownerId=1&page=10001&size=201"), 400, "VALIDATION_ERROR", "page:OUT_OF_RANGE", "size:OUT_OF_RANGE")
	expectErr(t, get("ownerId=1&page=a&size=b"), 400, "VALIDATION_ERROR", "page:INVALID_FORMAT", "size:INVALID_FORMAT")
	// 全項目をまとめて返す
	expectErr(t, get("keyword=&status=X&page=0"), 400, "VALIDATION_ERROR", "keyword:REQUIRED", "ownerId:REQUIRED", "page:OUT_OF_RANGE", "status:INVALID_FORMAT")
}

// ---------------------------------------------------------------
// A06 商品登録
// ---------------------------------------------------------------

func itemCreateBody(overrides map[string]any) map[string]any {
	b := map[string]any{
		"ownerId": 1, "skuCode": "SKU-9000001", "itemName": "テスト商品", "janCode": nil, "categoryCode": "FOOD01",
		"unitPrice": "298", "weightG": 1080, "lotManaged": true, "expiryManaged": false,
	}
	for k, v := range overrides {
		if v == "<delete>" {
			delete(b, k)
		} else {
			b[k] = v
		}
	}
	return b
}

func TestCreateItem(t *testing.T) {
	reset(t)
	tok := admin(t)
	post := func(o map[string]any) resp { return do(t, "POST", "/api/v1/items", tok, itemCreateBody(o)) }

	expect(t, post(map[string]any{"unknownKey": "ignored"}), 201, `{"itemId":101,"ownerId":1,"skuCode":"SKU-9000001","itemName":"テスト商品",
		"janCode":null,"categoryCode":"FOOD01","unitPrice":"298.00","weightG":1080,"lotManaged":true,"expiryManaged":false,
		"status":"ACTIVE","version":0,"createdAt":"<ts>","updatedAt":"<ts>"}`)
	r := do(t, "GET", "/api/v1/items/101", tok, nil)
	if field(t, r.Body, "createdAt") != field(t, r.Body, "updatedAt") {
		t.Errorf("createdAt と updatedAt は同じ時刻: %s", r.Body)
	}
	// 境界値（上限ちょうど）・金額の正規化・同じ SKU でも荷主が違えば登録できる
	expect(t, post(map[string]any{
		"ownerId": 3, "skuCode": "SKU-0000001" + strings.Repeat("9", 19), "itemName": strings.Repeat("品", 200),
		"janCode": "4900000000999", "categoryCode": "ABCDEFGH10", "unitPrice": "9999999999.9", "weightG": 1000000,
	}), 201, `{"itemId":102,"ownerId":3,"skuCode":"SKU-0000001`+strings.Repeat("9", 19)+`","itemName":"`+strings.Repeat("品", 200)+`",
		"janCode":"4900000000999","categoryCode":"ABCDEFGH10","unitPrice":"9999999999.90","weightG":1000000,"lotManaged":true,
		"expiryManaged":false,"status":"ACTIVE","version":0,"createdAt":"<ts>","updatedAt":"<ts>"}`)
	expect(t, post(map[string]any{"skuCode": "SKU-9000002", "unitPrice": "0", "weightG": 0}), 201, "")
	if got := field(t, do(t, "GET", "/api/v1/items/103", tok, nil).Body, "unitPrice"); got != "0.00" {
		t.Errorf("unitPrice = %v", got)
	}

	// 参照・重複
	expectErr(t, post(map[string]any{"ownerId": 999, "skuCode": "SKU-9000003"}), 422, "INVALID_REFERENCE", "ownerId:INVALID_REFERENCE")
	expectErr(t, post(map[string]any{"skuCode": "SKU-0000001"}), 409, "DUPLICATE", "skuCode:DUPLICATE_VALUE")
	// ロール
	expectErr(t, do(t, "POST", "/api/v1/items", op1(t), itemCreateBody(nil)), 403, "FORBIDDEN")

	// 検証
	all := map[string]any{"ownerId": nil, "skuCode": nil, "itemName": nil, "categoryCode": nil, "unitPrice": nil,
		"weightG": nil, "lotManaged": nil, "expiryManaged": "<delete>"}
	expectErr(t, post(all), 400, "VALIDATION_ERROR", "categoryCode:REQUIRED", "expiryManaged:REQUIRED", "itemName:REQUIRED",
		"lotManaged:REQUIRED", "ownerId:REQUIRED", "skuCode:REQUIRED", "unitPrice:REQUIRED", "weightG:REQUIRED")
	expectErr(t, post(map[string]any{"skuCode": "", "itemName": "", "categoryCode": "", "unitPrice": "", "janCode": ""}), 400,
		"VALIDATION_ERROR", "categoryCode:REQUIRED", "itemName:REQUIRED", "janCode:REQUIRED", "skuCode:REQUIRED", "unitPrice:REQUIRED")
	expectErr(t, post(map[string]any{"ownerId": 0, "weightG": -1}), 400, "VALIDATION_ERROR", "ownerId:OUT_OF_RANGE", "weightG:OUT_OF_RANGE")
	expectErr(t, post(map[string]any{"weightG": 1000001}), 400, "VALIDATION_ERROR", "weightG:OUT_OF_RANGE")
	expectErr(t, post(map[string]any{"skuCode": "sku-1", "categoryCode": "food01", "janCode": "490000000000"}), 400, "VALIDATION_ERROR",
		"categoryCode:INVALID_FORMAT", "janCode:INVALID_FORMAT", "skuCode:INVALID_FORMAT")
	expectErr(t, post(map[string]any{"skuCode": strings.Repeat("A", 31), "categoryCode": strings.Repeat("A", 11), "itemName": strings.Repeat("品", 201)}),
		400, "VALIDATION_ERROR", "categoryCode:TOO_LONG", "itemName:TOO_LONG", "skuCode:TOO_LONG")
	// パターンと長さの両方に違反したら INVALID_FORMAT
	expectErr(t, post(map[string]any{"skuCode": strings.Repeat("a", 31)}), 400, "VALIDATION_ERROR", "skuCode:INVALID_FORMAT")
	// 前後の空白は除去しない
	expectErr(t, post(map[string]any{"skuCode": " SKU-1"}), 400, "VALIDATION_ERROR", "skuCode:INVALID_FORMAT")
	for _, p := range []string{"01", "1.", ".5", "1.234", "-1", "10000000000", "1e3", "１"} {
		expectErr(t, post(map[string]any{"unitPrice": p}), 400, "VALIDATION_ERROR", "unitPrice:INVALID_FORMAT")
	}
}

// ---------------------------------------------------------------
// A07 商品更新
// ---------------------------------------------------------------

func itemUpdateBody(version int) string {
	return fmt.Sprintf(`{"itemName":"ボールペン 黒（改）","janCode":"4900000000002","categoryCode":"DAILY02",
		"unitPrice":"130.5","weightG":11,"status":"INACTIVE","version":%d,"ownerId":2,"skuCode":"X","lotManaged":true}`, version)
}

func TestUpdateItem(t *testing.T) {
	reset(t)
	tok := admin(t)
	expect(t, do(t, "PUT", "/api/v1/items/2", tok, itemUpdateBody(0)), 200, `{"itemId":2,"ownerId":1,"skuCode":"SKU-0000002",
		"itemName":"ボールペン 黒（改）","janCode":"4900000000002","categoryCode":"DAILY02","unitPrice":"130.50","weightG":11,
		"lotManaged":false,"expiryManaged":false,"status":"INACTIVE","version":1,"createdAt":"2026-11-01T00:00:00.123Z","updatedAt":"<ts>"}`)
	// 同じ version では更新できない
	expectErr(t, do(t, "PUT", "/api/v1/items/2", tok, itemUpdateBody(0)), 409, "VERSION_CONFLICT")
	// janCode を null に
	r := do(t, "PUT", "/api/v1/items/1", tok, `{"itemName":"x","janCode":null,"categoryCode":"A","unitPrice":"1","weightG":0,"status":"ACTIVE","version":0}`)
	expect(t, r, 200, "")
	if field(t, r.Body, "janCode") != nil || field(t, r.Body, "version").(fmt.Stringer).String() != "1" {
		t.Errorf("更新結果が正しくありません: %s", r.Body)
	}
	expectErr(t, do(t, "PUT", "/api/v1/items/9999", tok, itemUpdateBody(0)), 404, "NOT_FOUND")
	expectErr(t, do(t, "PUT", "/api/v1/items/0", tok, itemUpdateBody(0)), 404, "NOT_FOUND")
	expectErr(t, do(t, "PUT", "/api/v1/items/2", op1(t), itemUpdateBody(1)), 403, "FORBIDDEN")
	expectErr(t, do(t, "PUT", "/api/v1/items/2", tok, `{"itemName":"x","categoryCode":"A","unitPrice":"1","weightG":0,"status":"DELETED","version":-1}`),
		400, "VALIDATION_ERROR", "status:INVALID_FORMAT", "version:OUT_OF_RANGE")
}
