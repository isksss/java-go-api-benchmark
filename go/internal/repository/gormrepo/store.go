// Package gormrepo は GORM を使う repository（ORM版）。docs/06 の「ORM版のルール」に従う。
// 接続は pgx の database/sql ドライバと database/sql のプール。
package gormrepo

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/stdlib"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/isksss/java-go-api-benchmark/go/internal/config"
	"github.com/isksss/java-go-api-benchmark/go/internal/service"
)

const acquireTimeout = 5 * time.Second

type Store struct {
	sqlDB *sql.DB
	db    *gorm.DB
}

// Open は固定サイズ（最大 = アイドル = DB_POOL_SIZE、起動時に全接続を張る）のプールを作る。
// GORM の設定（PrepareStmt・SkipDefaultTransaction など）は既定のまま。ログだけは出さない。
func Open(ctx context.Context, c config.Config) (*Store, error) {
	cfg, err := pgx.ParseConfig(fmt.Sprintf("host=%s port=%s dbname=%s user=%s password=%s",
		c.DBHost, c.DBPort, c.DBName, c.DBUser, c.DBPassword))
	if err != nil {
		return nil, err
	}
	cfg.RuntimeParams["timezone"] = "UTC"
	sqlDB := stdlib.OpenDB(*cfg)
	sqlDB.SetMaxOpenConns(c.DBPoolSize)
	sqlDB.SetMaxIdleConns(c.DBPoolSize)
	sqlDB.SetConnMaxLifetime(0)
	sqlDB.SetConnMaxIdleTime(0)
	if err := warmUp(ctx, sqlDB, c.DBPoolSize); err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	db, err := gorm.Open(postgres.New(postgres.Config{Conn: sqlDB}), &gorm.Config{Logger: logger.Discard})
	if err != nil {
		_ = sqlDB.Close()
		return nil, err
	}
	return &Store{sqlDB: sqlDB, db: db}, nil
}

// warmUp は最小接続数の代わりに、起動時に n 本の接続を張ってアイドルに戻す。
func warmUp(ctx context.Context, db *sql.DB, n int) error {
	conns := make([]*sql.Conn, 0, n)
	defer func() {
		for _, c := range conns {
			_ = c.Close()
		}
	}()
	for range n {
		c, err := db.Conn(ctx)
		if err != nil {
			return err
		}
		if err := c.PingContext(ctx); err != nil {
			return err
		}
		conns = append(conns, c)
	}
	return nil
}

func (s *Store) Close() { _ = s.sqlDB.Close() }

// session は接続を1本取り（待ちは5秒まで）、それを使う GORM のセッションを作る。
func (s *Store) session(ctx context.Context) (*gorm.DB, func(), error) {
	actx, cancel := context.WithTimeout(ctx, acquireTimeout)
	defer cancel()
	conn, err := s.sqlDB.Conn(actx)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) && ctx.Err() == nil {
			return nil, nil, service.ErrPoolTimeout
		}
		return nil, nil, err
	}
	db := s.db.Session(&gorm.Session{NewDB: true, Context: ctx})
	db.Statement.ConnPool = conn
	return db, func() { _ = conn.Close() }, nil
}

func (s *Store) Read(ctx context.Context, fn func(q service.Queries) error) error {
	db, release, err := s.session(ctx)
	if err != nil {
		return err
	}
	defer release()
	return fn(&queries{db: db})
}

func (s *Store) Tx(ctx context.Context, fn func(q service.Queries) error) error {
	db, release, err := s.session(ctx)
	if err != nil {
		return err
	}
	defer release()
	return db.Transaction(func(tx *gorm.DB) error { return fn(&queries{db: tx}) })
}

type queries struct {
	db *gorm.DB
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
