// Package sqlcrepo は sqlc の生成コードと pgx/v5 を使う repository（SQL共通版）。
package sqlcrepo

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/isksss/java-go-api-benchmark/go/internal/config"
	"github.com/isksss/java-go-api-benchmark/go/internal/repository/sqlcrepo/db"
	"github.com/isksss/java-go-api-benchmark/go/internal/service"
)

const acquireTimeout = 5 * time.Second

type Store struct {
	pool *pgxpool.Pool
}

// Open は固定サイズ（最小 = 最大）のプールを作る。ステートメントキャッシュは pgx の既定のまま。
func Open(ctx context.Context, c config.Config) (*Store, error) {
	cfg, err := pgxpool.ParseConfig(fmt.Sprintf("host=%s port=%s dbname=%s user=%s password=%s",
		c.DBHost, c.DBPort, c.DBName, c.DBUser, c.DBPassword))
	if err != nil {
		return nil, err
	}
	cfg.MaxConns = int32(c.DBPoolSize)
	cfg.MinConns = int32(c.DBPoolSize)
	cfg.MinIdleConns = int32(c.DBPoolSize)
	cfg.MaxConnLifetime = 0
	cfg.MaxConnIdleTime = 0
	cfg.ConnConfig.RuntimeParams["timezone"] = "UTC"
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, err
	}
	return &Store{pool: pool}, nil
}

func (s *Store) Close() { s.pool.Close() }

func (s *Store) acquire(ctx context.Context) (*pgxpool.Conn, error) {
	actx, cancel := context.WithTimeout(ctx, acquireTimeout)
	defer cancel()
	conn, err := s.pool.Acquire(actx)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil {
			return nil, service.ErrPoolTimeout
		}
		return nil, err
	}
	return conn, nil
}

func (s *Store) Read(ctx context.Context, fn func(q service.Queries) error) error {
	conn, err := s.acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	return fn(&queries{q: db.New(conn), conn: conn})
}

func (s *Store) Tx(ctx context.Context, fn func(q service.Queries) error) error {
	conn, err := s.acquire(ctx)
	if err != nil {
		return err
	}
	defer conn.Release()
	tx, err := conn.Begin(ctx)
	if err != nil {
		return err
	}
	if err := fn(&queries{q: db.New(tx), conn: tx}); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}
	return tx.Commit(ctx)
}

// dbtx は検索系の手書きクエリで使う。
type dbtx interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

type queries struct {
	q    *db.Queries
	conn dbtx
}

var _ service.Queries = (*queries)(nil)

// OpenStore は app.OpenStore の形で Store を開く。
func OpenStore(ctx context.Context, c config.Config) (service.Store, func(), error) {
	s, err := Open(ctx, c)
	if err != nil {
		return nil, nil, err
	}
	return s, s.Close, nil
}
