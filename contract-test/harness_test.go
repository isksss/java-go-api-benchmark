// 契約テスト（docs/06_実装バリエーションと実装ルール.md）。
// 実装とは独立したブラックボックスのHTTPテスト。BASE_URL の API に対して流す。
// 各テストの前に db/small.sql を入れ直すため、DB にも接続する。
package contract

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
)

var (
	baseURL   = env("BASE_URL", "http://localhost:8080")
	jwtSecret = env("JWT_SECRET", "local-dev-secret-0123456789abcdef0123456789")
	dsn       = fmt.Sprintf("host=%s port=%s dbname=%s user=%s password=%s",
		env("DB_HOST", "localhost"), env("DB_PORT", "55432"), env("DB_NAME", "swms"),
		env("DB_USER", "swms"), env("DB_PASSWORD", "swms"))
	client = &http.Client{Timeout: 30 * time.Second}

	smallSQL  string
	resetOnce sync.Once
)

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}

func TestMain(m *testing.M) {
	b, err := os.ReadFile("../db/small.sql")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	smallSQL = string(b)
	os.Exit(m.Run())
}

// ---------------------------------------------------------------
// DB
// ---------------------------------------------------------------

func dbConn(t testing.TB) *pgx.Conn {
	t.Helper()
	conn, err := pgx.Connect(context.Background(), dsn)
	if err != nil {
		t.Fatalf("DB に接続できません: %v", err)
	}
	t.Cleanup(func() { conn.Close(context.Background()) })
	return conn
}

// reset は small データを入れ直す。更新系のテストは最初に呼ぶ。
func reset(t testing.TB) {
	t.Helper()
	conn := dbConn(t)
	if _, err := conn.Exec(context.Background(), smallSQL); err != nil {
		t.Fatalf("small.sql の投入に失敗: %v", err)
	}
}


// 更新系のテストのあとに参照系が走ると困るので、参照系も reset を使うのが基本。
func queryInt(t testing.TB, sql string, args ...any) int64 {
	t.Helper()
	var n int64
	if err := dbConn(t).QueryRow(context.Background(), sql, args...).Scan(&n); err != nil {
		t.Fatalf("%s: %v", sql, err)
	}
	return n
}

// ---------------------------------------------------------------
// HTTP
// ---------------------------------------------------------------

type resp struct {
	Status int
	Header http.Header
	Body   []byte
}

func do(t testing.TB, method, path, token string, body any, headers ...string) resp {
	t.Helper()
	var rd io.Reader
	switch b := body.(type) {
	case nil:
	case string:
		rd = strings.NewReader(b)
	case []byte:
		rd = bytes.NewReader(b)
	default:
		j, err := json.Marshal(b)
		if err != nil {
			t.Fatal(err)
		}
		rd = bytes.NewReader(j)
	}
	req, err := http.NewRequest(method, baseURL+path, rd)
	if err != nil {
		t.Fatal(err)
	}
	if rd != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	for i := 0; i+1 < len(headers); i += 2 {
		req.Header.Set(headers[i], headers[i+1])
	}
	res, err := client.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer res.Body.Close()
	b, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return resp{Status: res.StatusCode, Header: res.Header, Body: b}
}

var (
	tokenMu sync.Mutex
	tokens  = map[string]string{}
)

// login はトークンを返す（ユーザーごとに1回だけログインする）。
func login(t testing.TB, loginID string) string {
	t.Helper()
	tokenMu.Lock()
	defer tokenMu.Unlock()
	if tok, ok := tokens[loginID]; ok {
		return tok
	}
	r := do(t, "POST", "/api/v1/auth/login", "", map[string]string{"loginId": loginID, "password": "password"})
	if r.Status != 200 {
		t.Fatalf("login %s: %d %s", loginID, r.Status, r.Body)
	}
	var v struct {
		AccessToken string `json:"accessToken"`
	}
	if err := json.Unmarshal(r.Body, &v); err != nil {
		t.Fatal(err)
	}
	tokens[loginID] = v.AccessToken
	return v.AccessToken
}

func admin(t testing.TB) string  { return login(t, "admin0001") }
func op1(t testing.TB) string    { return login(t, "op0001") } // 倉庫1
func op2(t testing.TB) string    { return login(t, "op0002") } // 倉庫2
func viewer(t testing.TB) string { return login(t, "vw0001") } // 倉庫1・2

// expect はステータスと JSON を確かめる。want は JSON 文字列（キーの順番も比べる）。
// 文字列 "<ts>" は日時の形式、"<jwt>" は JWT の形式、"<any>" は何でもよい。
func expect(t testing.TB, r resp, status int, want string) {
	t.Helper()
	if r.Status != status {
		t.Fatalf("status = %d, want %d\nbody: %s", r.Status, status, r.Body)
	}
	if ct := r.Header.Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type = %q", ct)
	}
	if want == "" {
		return
	}
	got, err := parseOrdered(r.Body)
	if err != nil {
		t.Fatalf("レスポンスが JSON ではありません: %v\n%s", err, r.Body)
	}
	exp, err := parseOrdered([]byte(want))
	if err != nil {
		t.Fatalf("期待値が JSON ではありません: %v\n%s", err, want)
	}
	if msg := compare("$", exp, got); msg != "" {
		t.Fatalf("%s\n got: %s\nwant: %s", msg, r.Body, compact(want))
	}
}

// expectErr はエラーレスポンスを確かめる。details は "field:REASON" の並び（並び順も比べる）。
func expectErr(t testing.TB, r resp, status int, code string, details ...string) {
	t.Helper()
	ds := make([]string, len(details))
	for i, d := range details {
		f, reason, _ := strings.Cut(d, ":")
		ds[i] = fmt.Sprintf(`{"field":%q,"reason":%q}`, f, reason)
	}
	expect(t, r, status, fmt.Sprintf(`{"code":%q,"message":%q,"details":[%s]}`, code, messages[code], strings.Join(ds, ",")))
}

var messages = map[string]string{
	"MALFORMED_JSON":      "リクエストの形式が正しくありません",
	"VALIDATION_ERROR":    "入力値が正しくありません",
	"UNAUTHORIZED":        "認証に失敗しました",
	"FORBIDDEN":           "権限がありません",
	"NOT_FOUND":           "対象が見つかりません",
	"METHOD_NOT_ALLOWED":  "許可されていないメソッドです",
	"DUPLICATE":           "すでに登録されています",
	"VERSION_CONFLICT":    "他の更新と競合しました",
	"INVALID_STATUS":      "現在の状態では実行できません",
	"INSUFFICIENT_STOCK":  "在庫が不足しています",
	"LOCK_TIMEOUT":        "処理が混み合っています",
	"PAYLOAD_TOO_LARGE":   "リクエストが大きすぎます",
	"INVALID_REFERENCE":   "参照先が見つかりません",
	"RULE_VIOLATION":      "業務ルールに違反しています",
	"SERVICE_UNAVAILABLE": "処理が混み合っています",
}

func compact(s string) string {
	var b bytes.Buffer
	if err := json.Compact(&b, []byte(s)); err != nil {
		return s
	}
	return b.String()
}

// ---------------------------------------------------------------
// キーの順番を保つ JSON の比較
// ---------------------------------------------------------------

type kv struct {
	Key   string
	Value any
}

type object []kv

func parseOrdered(b []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(b))
	dec.UseNumber()
	v, err := parseValue(dec)
	if err != nil {
		return nil, err
	}
	if _, err := dec.Token(); err != io.EOF {
		return nil, fmt.Errorf("JSON のあとに余計なデータがあります")
	}
	return v, nil
}

func parseValue(dec *json.Decoder) (any, error) {
	tok, err := dec.Token()
	if err != nil {
		return nil, err
	}
	switch d := tok.(type) {
	case json.Delim:
		switch d {
		case '{':
			obj := object{}
			for dec.More() {
				kt, err := dec.Token()
				if err != nil {
					return nil, err
				}
				v, err := parseValue(dec)
				if err != nil {
					return nil, err
				}
				obj = append(obj, kv{Key: kt.(string), Value: v})
			}
			_, err := dec.Token()
			return obj, err
		case '[':
			arr := []any{}
			for dec.More() {
				v, err := parseValue(dec)
				if err != nil {
					return nil, err
				}
				arr = append(arr, v)
			}
			_, err := dec.Token()
			return arr, err
		}
	}
	return tok, nil
}

var (
	reTS  = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}Z$`)
	reJWT = regexp.MustCompile(`^[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+$`)
)

func compare(path string, want, got any) string {
	if s, ok := want.(string); ok {
		switch s {
		case "<any>":
			return ""
		case "<ts>":
			if g, ok := got.(string); ok && reTS.MatchString(g) {
				return ""
			}
			return fmt.Sprintf("%s: 日時の形式ではありません: %v", path, got)
		case "<jwt>":
			if g, ok := got.(string); ok && reJWT.MatchString(g) {
				return ""
			}
			return fmt.Sprintf("%s: JWT の形式ではありません: %v", path, got)
		}
	}
	switch w := want.(type) {
	case object:
		g, ok := got.(object)
		if !ok {
			return fmt.Sprintf("%s: オブジェクトではありません: %v", path, got)
		}
		if len(w) != len(g) {
			return fmt.Sprintf("%s: キーが違います: got %v, want %v", path, keys(g), keys(w))
		}
		for i := range w {
			if w[i].Key != g[i].Key {
				return fmt.Sprintf("%s: キーの順番が違います: got %v, want %v", path, keys(g), keys(w))
			}
			if msg := compare(path+"."+w[i].Key, w[i].Value, g[i].Value); msg != "" {
				return msg
			}
		}
		return ""
	case []any:
		g, ok := got.([]any)
		if !ok {
			return fmt.Sprintf("%s: 配列ではありません: %v", path, got)
		}
		if len(w) != len(g) {
			return fmt.Sprintf("%s: 要素数が違います: got %d, want %d", path, len(g), len(w))
		}
		for i := range w {
			if msg := compare(fmt.Sprintf("%s[%d]", path, i), w[i], g[i]); msg != "" {
				return msg
			}
		}
		return ""
	default:
		if fmt.Sprint(want) != fmt.Sprint(got) || fmt.Sprintf("%T", want) != fmt.Sprintf("%T", got) {
			return fmt.Sprintf("%s: got %v (%T), want %v (%T)", path, got, got, want, want)
		}
		return ""
	}
}

func keys(o object) []string {
	ks := make([]string, len(o))
	for i, x := range o {
		ks[i] = x.Key
	}
	return ks
}

// field は JSON から値を1つ取り出す（例: "lines.0.outboundOrderLineId"）。
func field(t testing.TB, body []byte, path string) any {
	t.Helper()
	var v any
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	if err := dec.Decode(&v); err != nil {
		t.Fatal(err)
	}
	for _, p := range strings.Split(path, ".") {
		switch x := v.(type) {
		case map[string]any:
			v = x[p]
		case []any:
			var i int
			fmt.Sscan(p, &i)
			v = x[i]
		}
	}
	return v
}
