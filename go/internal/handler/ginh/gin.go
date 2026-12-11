// Package ginh は Gin のルーティングとミドルウェア。
package ginh

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/isksss/java-go-api-benchmark/go/internal/apperr"
	"github.com/isksss/java-go-api-benchmark/go/internal/auth"
	"github.com/isksss/java-go-api-benchmark/go/internal/handler"
	"github.com/isksss/java-go-api-benchmark/go/internal/web"
)

const (
	keyRequestID = "requestId"
	keyUserID    = "userId"
)

// New はルーターを作る。Gin の標準ロガー・リカバリーは使わない。
func New(api *handler.API, jwt *auth.JWT) http.Handler {
	gin.SetMode(gin.ReleaseMode)
	r := gin.New()
	r.RedirectTrailingSlash = false
	r.RedirectFixedPath = false
	r.HandleMethodNotAllowed = true
	r.Use(accessLog)
	for _, rt := range api.Routes() {
		r.Handle(rt.Method, strings.ReplaceAll(rt.Path, "{id}", ":id"), route(rt, jwt))
	}
	r.NoRoute(func(c *gin.Context) { writeError(c, apperr.NotFound()) })
	r.NoMethod(func(c *gin.Context) { writeError(c, apperr.MethodNotAllowed()) })
	return r
}

func accessLog(c *gin.Context) {
	start := time.Now()
	id := web.RequestID(c.GetHeader(web.HeaderRequestID))
	c.Set(keyRequestID, id)
	c.Header(web.HeaderRequestID, id)
	c.Next()
	var uid *int64
	if v, ok := c.Get(keyUserID); ok {
		u := v.(int64)
		uid = &u
	}
	web.LogAccess(c.Request.Context(), id, c.Request.Method, c.Request.URL.Path, c.Writer.Status(), start, uid)
}

func route(rt handler.Route, jwt *auth.JWT) gin.HandlerFunc {
	return func(c *gin.Context) {
		req := &handler.Request{
			Ctx:    c.Request.Context(),
			PathID: c.Param("id"),
			Query:  c.Request.URL.Query(),
			Now:    web.Now(),
			ReadBody: func() ([]byte, error) {
				return web.ReadBody(http.MaxBytesReader(c.Writer, c.Request.Body, web.MaxBodyBytes))
			},
		}
		status, body, err := handler.Serve(rt, jwt, req, c.GetHeader("Authorization"), func(id int64) { c.Set(keyUserID, id) })
		if err != nil {
			writeError(c, err)
			return
		}
		web.WriteJSON(c.Writer, status, body)
	}
}

func writeError(c *gin.Context, err error) {
	status, body := web.ErrorResponse(c.Request.Context(), err, c.GetString(keyRequestID))
	web.WriteJSON(c.Writer, status, body)
}
