// Package service は業務ロジックとトランザクションの境界（docs/04_API詳細仕様.md の「処理」）を持つ。
package service

import (
	"context"
	"time"

	"github.com/isksss/java-go-api-benchmark/go/internal/apperr"
	"github.com/isksss/java-go-api-benchmark/go/internal/auth"
	"github.com/isksss/java-go-api-benchmark/go/internal/jsonx"
	"github.com/isksss/java-go-api-benchmark/go/internal/model"
)

type Service struct {
	store Store
	jwt   *auth.JWT
}

func New(store Store, jwt *auth.JWT) *Service {
	return &Service{store: store, jwt: jwt}
}

// Paging はページングの指定。
type Paging struct {
	Page int64
	Size int64
}

func (p Paging) offset() int64 { return (p.Page - 1) * p.Size }

// skip は明細の取得を省略するか（docs/03_API共通仕様.md のページング）。
func (p Paging) skip(total int64) bool { return total == 0 || p.offset() >= total }

func page[T any](items []T, p Paging, total int64) model.Page[T] {
	if items == nil {
		items = []T{}
	}
	return model.Page[T]{Items: items, Page: p.Page, Size: p.Size, TotalCount: total}
}

func checkWarehouse(p *auth.Principal, warehouseID int64) error {
	if !p.CanAccessWarehouse(warehouseID) {
		return apperr.Forbidden()
	}
	return nil
}

// ---------------------------------------------------------------
// A01 ログイン・A03 DBヘルスチェック
// ---------------------------------------------------------------

func (s *Service) Login(ctx context.Context, loginID, password string, now time.Time) (model.LoginResponse, error) {
	var (
		user *UserAuth
		whs  []int64
	)
	err := s.read(ctx, func(q Queries) error {
		var err error
		if user, err = q.FindUser(ctx, loginID); err != nil || user == nil || !user.IsActive {
			return err
		}
		whs, err = q.UserWarehouses(ctx, user.UserID)
		return err
	})
	if err != nil {
		return model.LoginResponse{}, err
	}
	if user == nil || !user.IsActive || !auth.CheckPassword(user.PasswordHash, password) {
		return model.LoginResponse{}, apperr.Unauthorized()
	}
	token, err := s.jwt.Issue(user.UserID, user.Role, whs, now)
	if err != nil {
		return model.LoginResponse{}, err
	}
	return model.LoginResponse{AccessToken: token, TokenType: "Bearer", ExpiresIn: auth.ExpiresIn}, nil
}

func (s *Service) PingDB(ctx context.Context) error {
	return s.read(ctx, func(q Queries) error { return q.Ping(ctx) })
}

// ---------------------------------------------------------------
// 商品（A04〜A07）
// ---------------------------------------------------------------

func (s *Service) GetItem(ctx context.Context, itemID int64) (model.Item, error) {
	var item *model.Item
	err := s.read(ctx, func(q Queries) error {
		var err error
		item, err = q.GetItem(ctx, itemID)
		return err
	})
	if err != nil {
		return model.Item{}, err
	}
	if item == nil {
		return model.Item{}, apperr.NotFound()
	}
	return *item, nil
}

func (s *Service) SearchItems(ctx context.Context, f ItemFilter, pg Paging) (model.Page[model.Item], error) {
	var (
		total int64
		items []model.Item
	)
	err := s.read(ctx, func(q Queries) error {
		var err error
		if total, err = q.CountItems(ctx, f); err != nil || pg.skip(total) {
			return err
		}
		items, err = q.SearchItems(ctx, f, pg.Size, pg.offset())
		return err
	})
	return page(items, pg, total), err
}

func (s *Service) CreateItem(ctx context.Context, in ItemInsert) (model.Item, error) {
	var item model.Item
	err := s.read(ctx, func(q Queries) error {
		ok, err := q.OwnerExists(ctx, in.OwnerID)
		if err != nil {
			return err
		}
		if !ok {
			return apperr.InvalidReference(apperr.One("ownerId", "INVALID_REFERENCE"))
		}
		item, err = q.InsertItem(ctx, in)
		if IsUniqueViolation(err) {
			return apperr.Duplicate(apperr.One("skuCode", "DUPLICATE_VALUE"))
		}
		return err
	})
	return item, err
}

func (s *Service) UpdateItem(ctx context.Context, in ItemUpdate) (model.Item, error) {
	var item *model.Item
	err := s.read(ctx, func(q Queries) error {
		var err error
		if item, err = q.UpdateItem(ctx, in); err != nil || item != nil {
			return err
		}
		exists, err := q.ItemExists(ctx, in.ItemID)
		if err != nil {
			return err
		}
		if !exists {
			return apperr.NotFound()
		}
		return apperr.VersionConflict()
	})
	if err != nil {
		return model.Item{}, err
	}
	return *item, nil
}

// ---------------------------------------------------------------
// 在庫（A08〜A10）
// ---------------------------------------------------------------

func (s *Service) SearchInventories(ctx context.Context, p *auth.Principal, f InventoryFilter, pg Paging) (model.Page[model.Inventory], error) {
	if err := checkWarehouse(p, f.WarehouseID); err != nil {
		return model.Page[model.Inventory]{}, err
	}
	var (
		total int64
		items []model.Inventory
	)
	err := s.read(ctx, func(q Queries) error {
		var err error
		if total, err = q.CountInventories(ctx, f); err != nil || pg.skip(total) {
			return err
		}
		items, err = q.SearchInventories(ctx, f, pg.Size, pg.offset())
		return err
	})
	return page(items, pg, total), err
}

func (s *Service) InventorySummary(ctx context.Context, p *auth.Principal, warehouseID, ownerID int64, pg Paging) (model.Page[model.InventorySummary], error) {
	if err := checkWarehouse(p, warehouseID); err != nil {
		return model.Page[model.InventorySummary]{}, err
	}
	var (
		total int64
		items []model.InventorySummary
	)
	err := s.read(ctx, func(q Queries) error {
		var err error
		if total, err = q.CountSummary(ctx, warehouseID, ownerID); err != nil || pg.skip(total) {
			return err
		}
		items, err = q.SearchSummary(ctx, warehouseID, ownerID, pg.Size, pg.offset())
		return err
	})
	return page(items, pg, total), err
}

var jst = time.FixedZone("Asia/Tokyo", 9*60*60)

// Transactions は受払履歴。日付は日本時間で解釈する。
func (s *Service) Transactions(ctx context.Context, p *auth.Principal, itemID *int64, warehouseID int64, from, to jsonx.Date, pg Paging) (model.Page[model.Transaction], error) {
	if err := checkWarehouse(p, warehouseID); err != nil {
		return model.Page[model.Transaction]{}, err
	}
	if itemID == nil {
		return model.Page[model.Transaction]{}, apperr.NotFound()
	}
	f := TxnFilter{
		ItemID:      *itemID,
		WarehouseID: warehouseID,
		From:        jstMidnight(from).UTC(),
		To:          jstMidnight(to).AddDate(0, 0, 1).UTC(),
	}
	var (
		total int64
		items []model.Transaction
	)
	err := s.read(ctx, func(q Queries) error {
		exists, err := q.ItemExists(ctx, f.ItemID)
		if err != nil {
			return err
		}
		if !exists {
			return apperr.NotFound()
		}
		if total, err = q.CountTransactions(ctx, f); err != nil || pg.skip(total) {
			return err
		}
		items, err = q.SearchTransactions(ctx, f, pg.Size, pg.offset())
		return err
	})
	return page(items, pg, total), err
}

func jstMidnight(d jsonx.Date) time.Time {
	t := d.Time()
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, jst)
}
