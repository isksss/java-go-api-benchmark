// Package validation はリクエストの解析と入力値の検証（docs/03・04）を持つ。
// フレームワークに依存しない。
package validation

import (
	"bytes"
	"encoding/json"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/isksss/java-go-api-benchmark/go/internal/apperr"
	"github.com/isksss/java-go-api-benchmark/go/internal/jsonx"
)

const (
	reasonRequired      = "REQUIRED"
	reasonInvalidFormat = "INVALID_FORMAT"
	reasonTooLong       = "TOO_LONG"
	reasonOutOfRange    = "OUT_OF_RANGE"
	reasonDuplicate     = "DUPLICATE_VALUE"
	reasonRequiredOneOf = "REQUIRED_ONE_OF"

	maxInt32 = 1<<31 - 1
	maxInt64 = 1<<63 - 1
)

// Decode は JSON のボディを dst に読み込む。構文・型の誤りは MALFORMED_JSON。
func Decode(body []byte, dst any) error {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return apperr.MalformedJSON()
	}
	if err := json.Unmarshal(trimmed, dst); err != nil {
		return apperr.MalformedJSON()
	}
	return nil
}

// checker は検証エラーを集める。1項目につき最初の1つだけを記録する。
type checker struct {
	details []apperr.Detail
}

func (c *checker) add(field, reason string) {
	c.details = append(c.details, apperr.Detail{Field: field, Reason: reason})
}

func (c *checker) err() error {
	if len(c.details) == 0 {
		return nil
	}
	return apperr.Validation(c.details)
}

// str は文字列を検証する。null・空文字は REQUIRED（任意項目でも空文字は REQUIRED）。
func (c *checker) str(field string, v *string, required bool, maxLen int, re *regexp.Regexp) (string, bool) {
	if v == nil {
		if required {
			c.add(field, reasonRequired)
		}
		return "", false
	}
	s := *v
	switch {
	case s == "":
		c.add(field, reasonRequired)
	case re != nil && !re.MatchString(s):
		c.add(field, reasonInvalidFormat)
	case maxLen > 0 && utf8.RuneCountInString(s) > maxLen:
		c.add(field, reasonTooLong)
	default:
		return s, true
	}
	return "", false
}

func (c *checker) int(field string, v *int64, required bool, min, max int64) (int64, bool) {
	if v == nil {
		if required {
			c.add(field, reasonRequired)
		}
		return 0, false
	}
	if *v < min || *v > max {
		c.add(field, reasonOutOfRange)
		return 0, false
	}
	return *v, true
}

func (c *checker) enum(field string, v *string, required bool, values ...string) (string, bool) {
	s, ok := c.str(field, v, required, 0, nil)
	if !ok {
		return "", false
	}
	for _, x := range values {
		if s == x {
			return s, true
		}
	}
	c.add(field, reasonInvalidFormat)
	return "", false
}

func (c *checker) date(field string, v *string, required bool) (jsonx.Date, bool) {
	s, ok := c.str(field, v, required, 0, nil)
	if !ok {
		return jsonx.Date{}, false
	}
	d, ok := jsonx.ParseDate(s)
	if !ok {
		c.add(field, reasonInvalidFormat)
	}
	return d, ok
}

func (c *checker) bool(field string, v *bool, required bool) (bool, bool) {
	if v == nil {
		if required {
			c.add(field, reasonRequired)
		}
		return false, false
	}
	return *v, true
}

// ---------------------------------------------------------------
// クエリパラメータ
// ---------------------------------------------------------------

type query struct {
	v url.Values
	c *checker
}

func (q query) raw(name string) *string {
	vals, ok := q.v[name]
	if !ok || len(vals) == 0 {
		return nil
	}
	return &vals[0]
}

func (q query) has(name string) bool { return q.raw(name) != nil }

var reInteger = regexp.MustCompile(`^-?[0-9]+$`)

// int は数値のクエリ値。数値として解釈できなければ INVALID_FORMAT。
func (q query) int(name string, required bool, min, max int64) (int64, bool) {
	s, ok := q.c.str(name, q.raw(name), required, 0, nil)
	if !ok {
		return 0, false
	}
	if !reInteger.MatchString(s) {
		q.c.add(name, reasonInvalidFormat)
		return 0, false
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil { // 桁あふれ
		q.c.add(name, reasonOutOfRange)
		return 0, false
	}
	return q.c.int(name, &n, true, min, max)
}

func (q query) intPtr(name string, min, max int64) *int64 {
	if n, ok := q.int(name, false, min, max); ok {
		return &n
	}
	return nil
}

func (q query) strPtr(name string, maxLen int) *string {
	if s, ok := q.c.str(name, q.raw(name), false, maxLen, nil); ok {
		return &s
	}
	return nil
}

func (q query) enumPtr(name string, values ...string) *string {
	if s, ok := q.c.enum(name, q.raw(name), false, values...); ok {
		return &s
	}
	return nil
}

// paging は page（既定 1、1〜10000）と size（既定 50、1〜200）。
func (q query) paging() (page, size int64) {
	page, size = 1, 50
	if q.has("page") {
		page, _ = q.int("page", true, 1, 10000)
	}
	if q.has("size") {
		size, _ = q.int("size", true, 1, 200)
	}
	return page, size
}

// escapeLike は LIKE の特殊文字をエスケープする。
func escapeLike(s string) string {
	if !strings.ContainsAny(s, `\%_`) {
		return s
	}
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(s)
}

func escapePtr(s *string) *string {
	if s == nil {
		return nil
	}
	e := escapeLike(*s)
	return &e
}

// PathID はパスの ID を解釈する。数値でない・0以下なら nil（存在しない扱い）。
func PathID(s string) *int64 {
	if s == "" || s[0] < '0' || s[0] > '9' {
		return nil
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil || n < 1 {
		return nil
	}
	return &n
}
