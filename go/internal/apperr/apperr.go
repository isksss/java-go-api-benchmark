// Package apperr は API のエラー（docs/03_API共通仕様.md）を表す。
package apperr

import (
	"errors"
	"net/http"
	"sort"
)

// Detail は項目単位のエラー。
type Detail struct {
	Field  string `json:"field"`
	Reason string `json:"reason"`
}

// Error は API のエラーレスポンスになるエラー。
type Error struct {
	Status  int
	Code    string
	Details []Detail
}

func (e *Error) Error() string { return e.Code }

// Body はレスポンスボディ。details は field → reason の昇順に並べる。
type Body struct {
	Code    string   `json:"code"`
	Message string   `json:"message"`
	Details []Detail `json:"details"`
}

func (e *Error) Body() Body {
	d := make([]Detail, len(e.Details))
	copy(d, e.Details)
	sort.SliceStable(d, func(i, j int) bool {
		if d[i].Field != d[j].Field {
			return d[i].Field < d[j].Field
		}
		return d[i].Reason < d[j].Reason
	})
	return Body{Code: e.Code, Message: messages[e.Code], Details: d}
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
	"INTERNAL_ERROR":      "システムエラーが発生しました",
	"SERVICE_UNAVAILABLE": "処理が混み合っています",
}

func newErr(status int, code string, details []Detail) *Error {
	if details == nil {
		details = []Detail{}
	}
	return &Error{Status: status, Code: code, Details: details}
}

func MalformedJSON() *Error        { return newErr(http.StatusBadRequest, "MALFORMED_JSON", nil) }
func Validation(d []Detail) *Error { return newErr(http.StatusBadRequest, "VALIDATION_ERROR", d) }
func Unauthorized() *Error         { return newErr(http.StatusUnauthorized, "UNAUTHORIZED", nil) }
func Forbidden() *Error            { return newErr(http.StatusForbidden, "FORBIDDEN", nil) }
func NotFound() *Error             { return newErr(http.StatusNotFound, "NOT_FOUND", nil) }
func MethodNotAllowed() *Error     { return newErr(http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", nil) }
func Duplicate(d []Detail) *Error  { return newErr(http.StatusConflict, "DUPLICATE", d) }
func VersionConflict() *Error      { return newErr(http.StatusConflict, "VERSION_CONFLICT", nil) }
func InvalidStatus() *Error        { return newErr(http.StatusConflict, "INVALID_STATUS", nil) }
func InsufficientStock(d []Detail) *Error {
	return newErr(http.StatusConflict, "INSUFFICIENT_STOCK", d)
}
func LockTimeout() *Error { return newErr(http.StatusConflict, "LOCK_TIMEOUT", nil) }
func PayloadTooLarge() *Error {
	return newErr(http.StatusRequestEntityTooLarge, "PAYLOAD_TOO_LARGE", nil)
}
func InvalidReference(d []Detail) *Error {
	return newErr(http.StatusUnprocessableEntity, "INVALID_REFERENCE", d)
}
func RuleViolation(d []Detail) *Error {
	return newErr(http.StatusUnprocessableEntity, "RULE_VIOLATION", d)
}
func Internal() *Error { return newErr(http.StatusInternalServerError, "INTERNAL_ERROR", nil) }
func ServiceUnavailable() *Error {
	return newErr(http.StatusServiceUnavailable, "SERVICE_UNAVAILABLE", nil)
}

// One は details が1件のエラーを作るための補助。
func One(field, reason string) []Detail { return []Detail{{Field: field, Reason: reason}} }

// As は err を *Error として取り出す。*Error でなければ 500 とみなす。
func As(err error) (*Error, bool) {
	var e *Error
	if errors.As(err, &e) {
		return e, true
	}
	return Internal(), false
}
