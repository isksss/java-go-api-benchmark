// Package echoh は Echo のルーティングとミドルウェア。
package echoh

import (
	"net/http"
	"strings"
	"time"

	"github.com/labstack/echo/v5"

	"github.com/isksss/java-go-api-benchmark/go/internal/apperr"
	"github.com/isksss/java-go-api-benchmark/go/internal/auth"
	"github.com/isksss/java-go-api-benchmark/go/internal/handler"
	"github.com/isksss/java-go-api-benchmark/go/internal/web"
)

const (
	keyRequestID = "requestId"
	keyUserID    = "userId"
)

// New はルーターを作る。Echo の標準ロガーは使わない。
func New(api *handler.API, jwt *auth.JWT) http.Handler {
	e := echo.New()
	e.HTTPErrorHandler = writeError
	e.Use(accessLog)
	for _, rt := range api.Routes() {
		e.Add(rt.Method, strings.ReplaceAll(rt.Path, "{id}", ":id"), route(rt, jwt))
	}
	return e
}

// accessLog はエラーのレスポンスも書いてからログを出す（Echo の HTTPErrorHandler はミドルウェアのあとに呼ばれるため）。
func accessLog(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c *echo.Context) error {
		start := time.Now()
		r := c.Request()
		id := web.RequestID(r.Header.Get(web.HeaderRequestID))
		c.Set(keyRequestID, id)
		c.Response().Header().Set(web.HeaderRequestID, id)
		if err := next(c); err != nil {
			writeError(c, err)
		}
		var uid *int64
		if v, ok := c.Get(keyUserID).(int64); ok {
			uid = &v
		}
		status := http.StatusOK
		if res, err := echo.UnwrapResponse(c.Response()); err == nil {
			status = res.Status
		}
		web.LogAccess(r.Context(), id, r.Method, r.URL.Path, status, start, uid)
		return nil
	}
}

func route(rt handler.Route, jwt *auth.JWT) echo.HandlerFunc {
	return func(c *echo.Context) error {
		r := c.Request()
		req := &handler.Request{
			Ctx:    r.Context(),
			PathID: c.Param("id"),
			Query:  c.QueryParams(),
			Now:    web.Now(),
			ReadBody: func() ([]byte, error) {
				return web.ReadBody(http.MaxBytesReader(c.Response(), r.Body, web.MaxBodyBytes))
			},
		}
		status, body, err := handler.Serve(rt, jwt, req, r.Header.Get("Authorization"), func(id int64) { c.Set(keyUserID, id) })
		if err != nil {
			return err
		}
		web.WriteJSON(c.Response(), status, body)
		return nil
	}
}

// writeError はルーターの 404・405 を仕様のエラーに置き換えて書く。
func writeError(c *echo.Context, err error) {
	switch echo.StatusCode(err) {
	case http.StatusNotFound:
		err = apperr.NotFound()
	case http.StatusMethodNotAllowed:
		err = apperr.MethodNotAllowed()
	}
	id, _ := c.Get(keyRequestID).(string)
	status, body := web.ErrorResponse(c.Request().Context(), err, id)
	web.WriteJSON(c.Response(), status, body)
}
