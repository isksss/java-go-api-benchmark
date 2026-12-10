package service

import (
	"context"
	"time"

	"github.com/isksss/java-go-api-benchmark/go/internal/apperr"
	"github.com/isksss/java-go-api-benchmark/go/internal/auth"
	"github.com/isksss/java-go-api-benchmark/go/internal/model"
)

// MoveRequest は A13 の入力（検証済み）。
type MoveRequest struct {
	InventoryID    int64
	ToLocationCode string
	Qty            int64
}

// Move は A13 ロケーション移動。
func (s *Service) Move(ctx context.Context, p *auth.Principal, in MoveRequest, now time.Time) (model.MoveResponse, error) {
	var res model.MoveResponse
	err := s.tx(ctx, func(q Queries) error {
		src, err := q.GetInventory(ctx, in.InventoryID)
		if err != nil {
			return err
		}
		if src == nil {
			return apperr.InvalidReference(apperr.One("inventoryId", "INVALID_REFERENCE"))
		}
		if err := checkWarehouse(p, src.WarehouseID); err != nil {
			return err
		}
		loc, err := q.FindLocation(ctx, src.WarehouseID, in.ToLocationCode)
		if err != nil {
			return err
		}
		if loc == nil || !loc.IsActive {
			return apperr.InvalidReference(apperr.One("toLocationCode", "INVALID_REFERENCE"))
		}
		if loc.LocationID == src.LocationID {
			return apperr.RuleViolation(apperr.One("toLocationCode", "RULE_VIOLATION"))
		}

		dstKey := *src
		dstKey.LocationID = loc.LocationID
		dstID, created, err := q.CreateInventoryIfAbsent(ctx, dstKey, now)
		if err != nil {
			return err
		}
		if !created {
			if dstID, err = q.FindInventoryByKey(ctx, dstKey); err != nil {
				return err
			}
		}

		locked, err := q.LockInventoryPair(ctx, src.InventoryID, dstID)
		if err != nil {
			return err
		}
		for _, r := range locked {
			if r.InventoryID == src.InventoryID && r.OnHandQty-r.AllocatedQty < in.Qty {
				return apperr.InsufficientStock(apperr.One("qty", "INSUFFICIENT_STOCK"))
			}
		}

		// inventory_id の昇順で更新する
		first, firstDelta, second, secondDelta := src.InventoryID, -in.Qty, dstID, in.Qty
		if dstID < src.InventoryID {
			first, firstDelta, second, secondDelta = dstID, in.Qty, src.InventoryID, -in.Qty
		}
		if err := q.AddOnHand(ctx, first, firstDelta, now); err != nil {
			return err
		}
		if err := q.AddOnHand(ctx, second, secondDelta, now); err != nil {
			return err
		}

		out := Txn{
			WarehouseID: src.WarehouseID, OwnerID: src.OwnerID, ItemID: src.ItemID, LocationID: src.LocationID,
			InventoryID: src.InventoryID, LotNo: src.LotNo, ExpiryDate: src.ExpiryDate, Qty: -in.Qty,
			UserID: p.UserID, OccurredAt: now,
		}
		inTxn := out
		inTxn.LocationID, inTxn.InventoryID, inTxn.Qty = loc.LocationID, dstID, in.Qty
		if err := q.InsertMoveTxns(ctx, out, inTxn); err != nil {
			return err
		}

		views, err := q.InventoryPairView(ctx, src.InventoryID, dstID)
		if err != nil {
			return err
		}
		for _, v := range views {
			if v.InventoryID == src.InventoryID {
				res.From = v
			} else {
				res.To = v
			}
		}
		return nil
	})
	return res, err
}
