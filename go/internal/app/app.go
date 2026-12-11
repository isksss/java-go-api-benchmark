// Package app はサーバーの起動処理（6実装で共通）。
package app

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/isksss/java-go-api-benchmark/go/internal/auth"
	"github.com/isksss/java-go-api-benchmark/go/internal/config"
	"github.com/isksss/java-go-api-benchmark/go/internal/handler"
	"github.com/isksss/java-go-api-benchmark/go/internal/service"
	"github.com/isksss/java-go-api-benchmark/go/internal/web"
)

// OpenStore は DB 接続を開く。戻り値の関数で閉じる。
type OpenStore func(ctx context.Context, c config.Config) (service.Store, func(), error)

// NewRouter はフレームワークのルーターを作る。
type NewRouter func(api *handler.API, jwt *auth.JWT) http.Handler

// Run は設定を読み、サーバーを起動して SIGTERM・SIGINT まで動かす。
func Run(open OpenStore, router NewRouter) {
	if err := run(open, router); err != nil {
		web.AppLogger.Error(err.Error())
		os.Exit(1)
	}
}

func run(open OpenStore, router NewRouter) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	c, err := config.Load()
	if err != nil {
		return err
	}
	store, closeStore, err := open(ctx, c)
	if err != nil {
		return err
	}
	defer closeStore()

	jwt := auth.NewJWT(c.JWTSecret)
	api := handler.New(service.New(store, jwt))
	srv := &http.Server{
		Addr:         ":" + c.Port,
		Handler:      router(api, jwt),
		ReadTimeout:  web.ReadTimeout,
		WriteTimeout: web.WriteTimeout,
		IdleTimeout:  web.IdleTimeout,
		ErrorLog:     slog.NewLogLogger(web.AppLogger.Handler(), slog.LevelWarn),
	}
	errCh := make(chan error, 1)
	go func() { errCh <- srv.ListenAndServe() }()
	select {
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
		return nil
	case <-ctx.Done():
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	return srv.Shutdown(shutdownCtx)
}
