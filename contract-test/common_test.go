package contract

import (
	"encoding/base64"
	"encoding/json"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// ---------------------------------------------------------------
// ルーティング・ヘルスチェック・リクエストID
// ---------------------------------------------------------------

func TestHealth(t *testing.T) {
	expect(t, do(t, "GET", "/health", "", nil), 200, `{"status":"UP"}`)
	expect(t, do(t, "GET", "/health/db", "", nil), 200, `{"status":"UP"}`)
}

func TestRouting(t *testing.T) {
	// 未定義のパス → 404（認証より先）
	expectErr(t, do(t, "GET", "/api/v1/nothing", "", nil), 404, "NOT_FOUND")
	expectErr(t, do(t, "GET", "/api/v1/items/1/nothing", "", nil), 404, "NOT_FOUND")
	expectErr(t, do(t, "GET", "/", "", nil), 404, "NOT_FOUND")
	// 定義済みパスへの未定義メソッド → 405（認証より先）
	expectErr(t, do(t, "DELETE", "/api/v1/items/1", "", nil), 405, "METHOD_NOT_ALLOWED")
	expectErr(t, do(t, "PUT", "/api/v1/items", "", nil), 405, "METHOD_NOT_ALLOWED")
	expectErr(t, do(t, "GET", "/api/v1/auth/login", "", nil), 405, "METHOD_NOT_ALLOWED")
	expectErr(t, do(t, "POST", "/health", "", nil), 405, "METHOD_NOT_ALLOWED")
	expectErr(t, do(t, "GET", "/api/v1/outbound-orders/1/allocate", "", nil), 405, "METHOD_NOT_ALLOWED")
	expectErr(t, do(t, "PUT", "/api/v1/outbound-orders/bulk", "", nil), 405, "METHOD_NOT_ALLOWED")
}

var reUUIDv4 = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func TestRequestID(t *testing.T) {
	r := do(t, "GET", "/health", "", nil, "X-Request-Id", "req-abc-123")
	if got := r.Header.Get("X-Request-Id"); got != "req-abc-123" {
		t.Errorf("X-Request-Id = %q", got)
	}
	r = do(t, "GET", "/health", "", nil)
	if got := r.Header.Get("X-Request-Id"); !reUUIDv4.MatchString(got) {
		t.Errorf("X-Request-Id = %q（UUID v4 ではない）", got)
	}
	// エラーのときも返す
	r = do(t, "GET", "/nothing", "", nil, "X-Request-Id", "req-err")
	if got := r.Header.Get("X-Request-Id"); got != "req-err" {
		t.Errorf("X-Request-Id = %q", got)
	}
}

// ---------------------------------------------------------------
// A01 ログイン・JWT
// ---------------------------------------------------------------

func decodeClaims(t *testing.T, token string) (header, payload string) {
	t.Helper()
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		t.Fatalf("JWT ではありません: %s", token)
	}
	h, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		t.Fatal(err)
	}
	p, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		t.Fatal(err)
	}
	return string(h), string(p)
}

func TestLogin(t *testing.T) {
	before := time.Now().Unix()
	r := do(t, "POST", "/api/v1/auth/login", "", `{"loginId":"op0004","password":"password"}`)
	expect(t, r, 200, `{"accessToken":"<jwt>","tokenType":"Bearer","expiresIn":3600}`)
	tok := field(t, r.Body, "accessToken").(string)
	h, p := decodeClaims(t, tok)
	expect(t, resp{Status: 200, Header: jsonHeader, Body: []byte(h)}, 200, `{"alg":"HS256","typ":"JWT"}`)
	// クレームの順番と、担当倉庫の昇順
	expect(t, resp{Status: 200, Header: jsonHeader, Body: []byte(p)}, 200, `{"iss":"swms","sub":"6","role":"OPERATOR","whs":[1,2,3],"iat":"<any>","exp":"<any>"}`)
	var c struct{ Iat, Exp int64 }
	_ = json.Unmarshal([]byte(p), &c)
	if c.Exp != c.Iat+3600 || c.Iat < before-1 || c.Iat > time.Now().Unix()+1 {
		t.Errorf("iat/exp が正しくありません: %+v", c)
	}

	// ADMIN の whs は空配列
	r = do(t, "POST", "/api/v1/auth/login", "", `{"loginId":"admin0001","password":"password"}`)
	_, p = decodeClaims(t, field(t, r.Body, "accessToken").(string))
	expect(t, resp{Status: 200, Header: jsonHeader, Body: []byte(p)}, 200, `{"iss":"swms","sub":"1","role":"ADMIN","whs":[],"iat":"<any>","exp":"<any>"}`)

	// 失敗（理由は区別しない）
	expectErr(t, do(t, "POST", "/api/v1/auth/login", "", `{"loginId":"op0001","password":"wrong"}`), 401, "UNAUTHORIZED")
	expectErr(t, do(t, "POST", "/api/v1/auth/login", "", `{"loginId":"op0003","password":"password"}`), 401, "UNAUTHORIZED")
	expectErr(t, do(t, "POST", "/api/v1/auth/login", "", `{"loginId":"nobody","password":"password"}`), 401, "UNAUTHORIZED")

	// 検証
	expectErr(t, do(t, "POST", "/api/v1/auth/login", "", `{}`), 400, "VALIDATION_ERROR", "loginId:REQUIRED", "password:REQUIRED")
	expectErr(t, do(t, "POST", "/api/v1/auth/login", "", `{"loginId":"","password":null}`), 400, "VALIDATION_ERROR", "loginId:REQUIRED", "password:REQUIRED")
	expectErr(t, do(t, "POST", "/api/v1/auth/login", "", map[string]string{"loginId": strings.Repeat("a", 51), "password": strings.Repeat("p", 73)}),
		400, "VALIDATION_ERROR", "loginId:TOO_LONG", "password:TOO_LONG")
	// 上限ちょうどは検証を通る（ユーザーがいないので 401）
	expectErr(t, do(t, "POST", "/api/v1/auth/login", "", map[string]string{"loginId": strings.Repeat("a", 50), "password": strings.Repeat("p", 72)}), 401, "UNAUTHORIZED")
	expectErr(t, do(t, "POST", "/api/v1/auth/login", "", `{"loginId":1,"password":"x"}`), 400, "MALFORMED_JSON")
	expectErr(t, do(t, "POST", "/api/v1/auth/login", "", `{"loginId":`), 400, "MALFORMED_JSON")
}

var jsonHeader = map[string][]string{"Content-Type": {"application/json"}}

func sign(t *testing.T, method jwt.SigningMethod, key any, claims jwt.MapClaims) string {
	t.Helper()
	s, err := jwt.NewWithClaims(method, claims).SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestAuthentication(t *testing.T) {
	now := time.Now().Unix()
	valid := jwt.MapClaims{"iss": "swms", "sub": "2", "role": "OPERATOR", "whs": []int{1}, "iat": now, "exp": now + 3600}
	ok := sign(t, jwt.SigningMethodHS256, []byte(jwtSecret), valid)
	expect(t, do(t, "GET", "/api/v1/items/1", ok, nil), 200, "")

	cases := map[string]string{
		"トークンなし": "",
		"署名不正":   sign(t, jwt.SigningMethodHS256, []byte("another-secret-0123456789abcdefghijk"), valid),
		"期限切れ": sign(t, jwt.SigningMethodHS256, []byte(jwtSecret), jwt.MapClaims{
			"iss": "swms", "sub": "2", "role": "OPERATOR", "whs": []int{1}, "iat": now - 7200, "exp": now - 1}),
		"iss違い": sign(t, jwt.SigningMethodHS256, []byte(jwtSecret), jwt.MapClaims{
			"iss": "other", "sub": "2", "role": "OPERATOR", "whs": []int{1}, "iat": now, "exp": now + 3600}),
		"HS512": sign(t, jwt.SigningMethodHS512, []byte(jwtSecret), valid),
		"alg none": func() string {
			s, _ := jwt.NewWithClaims(jwt.SigningMethodNone, valid).SignedString(jwt.UnsafeAllowNoneSignatureType)
			return s
		}(),
		"壊れたトークン": "abc.def.ghi",
	}
	for name, tok := range cases {
		t.Run(name, func(t *testing.T) {
			expectErr(t, do(t, "GET", "/api/v1/items/1", tok, nil), 401, "UNAUTHORIZED")
		})
	}
	// Bearer 以外の形式
	expectErr(t, do(t, "GET", "/api/v1/items/1", "", nil, "Authorization", "Basic YTpi"), 401, "UNAUTHORIZED")
	// 認証は定義済みパスのパスパラメータの判定より先
	expectErr(t, do(t, "GET", "/api/v1/items/abc", "", nil), 401, "UNAUTHORIZED")
}

// ---------------------------------------------------------------
// 判定の順番（docs/03 の「判定の順番」）
// ---------------------------------------------------------------

func TestCheckOrder(t *testing.T) {
	reset(t)
	big := `{"x":"` + strings.Repeat("a", 1<<20) + `"}`

	// 認証 → ロール → JSON
	expectErr(t, do(t, "POST", "/api/v1/items", "", `{`), 401, "UNAUTHORIZED")
	expectErr(t, do(t, "POST", "/api/v1/items", op1(t), `{`), 403, "FORBIDDEN")
	expectErr(t, do(t, "POST", "/api/v1/items", op1(t), big), 403, "FORBIDDEN")
	expectErr(t, do(t, "POST", "/api/v1/inbound-plans", viewer(t), `{`), 403, "FORBIDDEN")
	expectErr(t, do(t, "POST", "/api/v1/outbound-orders/1/allocate", viewer(t), nil), 403, "FORBIDDEN")

	// ボディの形式・サイズ
	expectErr(t, do(t, "POST", "/api/v1/items", admin(t), big), 413, "PAYLOAD_TOO_LARGE")
	expectErr(t, do(t, "POST", "/api/v1/items", admin(t), `{`), 400, "MALFORMED_JSON")
	expectErr(t, do(t, "POST", "/api/v1/items", admin(t), ``), 400, "MALFORMED_JSON")
	expectErr(t, do(t, "POST", "/api/v1/items", admin(t), `null`), 400, "MALFORMED_JSON")
	expectErr(t, do(t, "POST", "/api/v1/items", admin(t), `[]`), 400, "MALFORMED_JSON")
	expectErr(t, do(t, "POST", "/api/v1/items", admin(t), `{"ownerId":"1"}`), 400, "MALFORMED_JSON")
	expectErr(t, do(t, "POST", "/api/v1/items", admin(t), `{"ownerId":1.5}`), 400, "MALFORMED_JSON")
	expectErr(t, do(t, "POST", "/api/v1/items", admin(t), `{"lotManaged":"true"}`), 400, "MALFORMED_JSON")
	expectErr(t, do(t, "POST", "/api/v1/items", admin(t), `{"unitPrice":298}`), 400, "MALFORMED_JSON")
	expectErr(t, do(t, "POST", "/api/v1/items", admin(t), `{} {}`), 400, "MALFORMED_JSON")

	// 検証 → リクエストの warehouseId による倉庫スコープ
	expectErr(t, do(t, "GET", "/api/v1/inventories?warehouseId=2&itemId=0", op1(t), nil), 400, "VALIDATION_ERROR", "itemId:OUT_OF_RANGE")
	expectErr(t, do(t, "GET", "/api/v1/inventories?warehouseId=2&itemId=1", op1(t), nil), 403, "FORBIDDEN")
	// 倉庫スコープ → パスのリソースの存在
	expectErr(t, do(t, "GET", "/api/v1/items/9999/transactions?warehouseId=2&from=2026-12-01&to=2026-12-02", op1(t), nil), 403, "FORBIDDEN")
	// 検証 → パスのリソースの存在（数値でない ID も存在しない扱い）
	expectErr(t, do(t, "PUT", "/api/v1/items/abc", admin(t), `{}`), 400, "VALIDATION_ERROR",
		"categoryCode:REQUIRED", "itemName:REQUIRED", "status:REQUIRED", "unitPrice:REQUIRED", "version:REQUIRED", "weightG:REQUIRED")
	expectErr(t, do(t, "PUT", "/api/v1/items/abc", admin(t), itemUpdateBody(0)), 404, "NOT_FOUND")
	// パスのリソースの存在 → リソースから判明する倉庫スコープ
	expectErr(t, do(t, "GET", "/api/v1/outbound-orders/9999", op2(t), nil), 404, "NOT_FOUND")
	expectErr(t, do(t, "GET", "/api/v1/outbound-orders/1", op2(t), nil), 403, "FORBIDDEN")
	// リソースの倉庫スコープ → 状態
	expectErr(t, do(t, "POST", "/api/v1/outbound-orders/3/ship", op2(t), nil), 403, "FORBIDDEN")
	expectErr(t, do(t, "POST", "/api/v1/outbound-orders/3/ship", op1(t), nil), 409, "INVALID_STATUS")
}
