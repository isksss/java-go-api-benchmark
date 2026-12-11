// Package web はフレームワークに依存しない HTTP の部品（アクセスログ、リクエストID、エラー、認証）を持つ。
package web

import (
	"encoding/json"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"runtime/debug"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/isksss/java-go-api-benchmark/go/internal/apperr"
	"github.com/isksss/java-go-api-benchmark/go/internal/auth"
)

const (
	HeaderRequestID = "X-Request-Id"
	MaxBodyBytes    = 1 << 20

	ReadTimeout  = 30 * time.Second
	WriteTimeout = 30 * time.Second
	IdleTimeout  = 60 * time.Second
)

// ---------------------------------------------------------------
// ログ
// ---------------------------------------------------------------

const tsLayout = "2006-01-02T15:04:05.000Z"

func newJSONLogger(level slog.Level) *slog.Logger {
	return slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: level,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if len(groups) > 0 {
				return a
			}
			switch a.Key {
			case slog.TimeKey:
				return slog.String("ts", a.Value.Time().UTC().Format(tsLayout))
			case slog.MessageKey:
				if a.Value.String() == "" {
					return slog.Attr{}
				}
			}
			return a
		},
	}))
}

// AccessLogger はアクセスログ（1リクエスト1行のJSON）を出す。
var AccessLogger = newJSONLogger(slog.LevelInfo)

// AppLogger はアプリのログ。WARN 以上だけを出す。
var AppLogger = newJSONLogger(slog.LevelWarn)

// LogAccess は docs/03 の形式でアクセスログを出す。
func LogAccess(ctx context.Context, requestID, method, path string, status int, start time.Time, userID *int64) {
	var uid slog.Attr
	if userID != nil {
		uid = slog.Int64("userId", *userID)
	} else {
		uid = slog.Any("userId", nil)
	}
	AccessLogger.LogAttrs(ctx, slog.LevelInfo, "",
		slog.String("requestId", requestID),
		slog.String("method", method),
		slog.String("path", path),
		slog.Int("status", status),
		slog.Int64("durationMs", time.Since(start).Milliseconds()),
		uid,
	)
}

// RequestID はリクエストの X-Request-Id を返す。無ければ UUID v4 を作る。
func RequestID(header string) string {
	if header != "" {
		return header
	}
	return uuid.NewString()
}

// ---------------------------------------------------------------
// エラー
// ---------------------------------------------------------------

// ErrorResponse はエラーをステータスとボディにする。想定外のエラーは 500 にしてログに出す。
func ErrorResponse(ctx context.Context, err error, requestID string) (int, apperr.Body) {
	ae, ok := apperr.As(err)
	if !ok || ae.Status >= 500 {
		AppLogger.LogAttrs(ctx, slog.LevelError, err.Error(),
			slog.String("requestId", requestID),
			slog.String("stack", string(debug.Stack())))
	}
	return ae.Status, ae.Body()
}

// ReadBody はボディを上限付きで読む。上限を超えたら 413。
func ReadBody(r io.Reader) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, MaxBodyBytes+1))
	if err != nil {
		var mbe *http.MaxBytesError
		if errors.As(err, &mbe) {
			return nil, apperr.PayloadTooLarge()
		}
		return nil, fmt.Errorf("read body: %w", err)
	}
	if len(b) > MaxBodyBytes {
		return nil, apperr.PayloadTooLarge()
	}
	return b, nil
}

// ---------------------------------------------------------------
// 認証
// ---------------------------------------------------------------

// Authenticate は Authorization ヘッダーの Bearer トークンを検証する。
func Authenticate(jwt *auth.JWT, header string, now time.Time) (*auth.Principal, error) {
	const prefix = "Bearer "
	if len(header) <= len(prefix) || !strings.EqualFold(header[:len(prefix)], prefix) {
		return nil, apperr.Unauthorized()
	}
	p, err := jwt.Verify(header[len(prefix):], now)
	if err != nil {
		return nil, apperr.Unauthorized()
	}
	return p, nil
}

// Now はリクエスト受付時の現在時刻（UTC、マイクロ秒精度）。
func Now() time.Time { return time.Now().UTC().Truncate(time.Microsecond) }

// WriteJSON は JSON のレスポンスを書く（encoding/json、末尾に改行）。
func WriteJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
