// Package std は標準 net/http（ServeMux のパターン機能）のルーティングとミドルウェア。
package std

import (
	"net/http"
	"time"

	"github.com/isksss/java-go-api-benchmark/go/internal/apperr"
	"github.com/isksss/java-go-api-benchmark/go/internal/auth"
	"github.com/isksss/java-go-api-benchmark/go/internal/handler"
	"github.com/isksss/java-go-api-benchmark/go/internal/web"
)

// New はルーターを作る。
func New(api *handler.API, jwt *auth.JWT) http.Handler {
	mux := http.NewServeMux()
	paths := http.NewServeMux() // 404 と 405 の区別に使う（パスだけで照合する）
	seen := map[string]bool{}
	for _, rt := range api.Routes() {
		mux.Handle(rt.Method+" "+rt.Path, route(rt, jwt))
		if !seen[rt.Path] {
			seen[rt.Path] = true
			paths.Handle(rt.Path, http.NotFoundHandler())
		}
	}
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if _, pattern := paths.Handler(r); pattern != "" {
			writeError(w, r, apperr.MethodNotAllowed())
			return
		}
		writeError(w, r, apperr.NotFound())
	})
	return accessLog(mux)
}

// state はアクセスログに出す値をハンドラーから受け取る。
type state struct {
	requestID string
	userID    *int64
}

type stateKey struct{}

type statusWriter struct {
	http.ResponseWriter
	status int
}

func (w *statusWriter) WriteHeader(code int) {
	w.status = code
	w.ResponseWriter.WriteHeader(code)
}

func accessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		st := &state{requestID: web.RequestID(r.Header.Get(web.HeaderRequestID))}
		w.Header().Set(web.HeaderRequestID, st.requestID)
		sw := &statusWriter{ResponseWriter: w, status: http.StatusOK}
		next.ServeHTTP(sw, r.WithContext(contextWith(r, st)))
		web.LogAccess(r.Context(), st.requestID, r.Method, r.URL.Path, sw.status, start, st.userID)
	})
}

func route(rt handler.Route, jwt *auth.JWT) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		req := &handler.Request{
			Ctx:    r.Context(),
			PathID: r.PathValue("id"),
			Query:  r.URL.Query(),
			Now:    web.Now(),
			ReadBody: func() ([]byte, error) {
				return web.ReadBody(http.MaxBytesReader(w, r.Body, web.MaxBodyBytes))
			},
		}
		status, body, err := handler.Serve(rt, jwt, req, r.Header.Get("Authorization"), func(id int64) { stateOf(r).userID = &id })
		if err != nil {
			writeError(w, r, err)
			return
		}
		web.WriteJSON(w, status, body)
	})
}

func writeError(w http.ResponseWriter, r *http.Request, err error) {
	status, body := web.ErrorResponse(r.Context(), err, stateOf(r).requestID)
	web.WriteJSON(w, status, body)
}
