package service

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/isksss/java-go-api-benchmark/go/internal/apperr"
)

const (
	sqlStateDeadlock         = "40P01"
	sqlStateUniqueViolation  = "23505"
	sqlStateLockNotAvailable = "55P03"
	sqlStateQueryCanceled    = "57014"

	inventoryKeyConstraint = "uq_inventories_key"

	maxAttempts = 3
)

// IsUniqueViolation は一意制約違反かを返す。
func IsUniqueViolation(err error) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == sqlStateUniqueViolation
}

// retryable はトランザクションをやり直す対象か（デッドロック、在庫行の同時作成）。
func retryable(err error) bool {
	var pg *pgconn.PgError
	if !errors.As(err, &pg) {
		return false
	}
	switch pg.Code {
	case sqlStateDeadlock:
		return true
	case sqlStateUniqueViolation:
		return pg.ConstraintName == inventoryKeyConstraint
	}
	return false
}

// toAppErr は DB のエラーを API のエラーにする（docs/03_API共通仕様.md の表）。
func toAppErr(err error) error {
	if err == nil {
		return nil
	}
	var ae *apperr.Error
	if errors.As(err, &ae) {
		return ae
	}
	if errors.Is(err, ErrPoolTimeout) {
		return apperr.ServiceUnavailable()
	}
	var pg *pgconn.PgError
	if errors.As(err, &pg) {
		switch pg.Code {
		case sqlStateLockNotAvailable:
			return apperr.LockTimeout()
		case sqlStateQueryCanceled:
			return apperr.ServiceUnavailable()
		}
	}
	return err
}

// read は自動コミットで fn を実行する。
func (s *Service) read(ctx context.Context, fn func(q Queries) error) error {
	return toAppErr(s.store.Read(ctx, fn))
}

// tx は1トランザクションで fn を実行する。デッドロックなどは合計3回まで最初からやり直す。
func (s *Service) tx(ctx context.Context, fn func(q Queries) error) error {
	var err error
	for range maxAttempts {
		err = s.store.Tx(ctx, fn)
		if err == nil || !retryable(err) {
			return toAppErr(err)
		}
	}
	return apperr.ServiceUnavailable()
}
