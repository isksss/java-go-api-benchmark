package service

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/isksss/java-go-api-benchmark/go/internal/apperr"
	"github.com/isksss/java-go-api-benchmark/go/internal/auth"
	"github.com/isksss/java-go-api-benchmark/go/internal/model"
)

// InboundPlanCreate は A11 の入力（検証済み）。
type InboundPlanCreate struct {
	InboundPlanInsert
	Lines []InboundLineInsert
}

// CreateInboundPlan は A11 入荷予定登録。
func (s *Service) CreateInboundPlan(ctx context.Context, p *auth.Principal, in InboundPlanCreate) (model.InboundPlan, error) {
	if err := checkWarehouse(p, in.WarehouseID); err != nil {
		return model.InboundPlan{}, err
	}
	var plan model.InboundPlan
	err := s.tx(ctx, func(q Queries) error {
		itemIDs := make([]int64, len(in.Lines))
		for i, l := range in.Lines {
			itemIDs[i] = l.ItemID
		}
		refs, err := checkRefs(ctx, q, in.WarehouseID, in.OwnerID, uniqueInt64(itemIDs), "")
		if err != nil {
			return err
		}
		// 商品の存在・荷主・状態
		var details []apperr.Detail
		for i, l := range in.Lines {
			if !refs.itemOK(l.ItemID, in.OwnerID) {
				details = append(details, apperr.Detail{Field: fmt.Sprintf("lines[%d].itemId", i), Reason: "INVALID_REFERENCE"})
			}
		}
		details = append(refs.details, details...)
		if len(details) > 0 {
			return apperr.InvalidReference(details)
		}
		// ロット・期限の管理区分
		for i, l := range in.Lines {
			it := refs.items[l.ItemID]
			if it.LotManaged != (l.LotNo != "") {
				details = append(details, apperr.Detail{Field: fmt.Sprintf("lines[%d].lotNo", i), Reason: "RULE_VIOLATION"})
			}
			if it.ExpiryManaged != (l.ExpiryDate != nil) {
				details = append(details, apperr.Detail{Field: fmt.Sprintf("lines[%d].expiryDate", i), Reason: "RULE_VIOLATION"})
			}
		}
		if len(details) > 0 {
			return apperr.RuleViolation(details)
		}

		planID, err := q.InsertInboundPlan(ctx, in.InboundPlanInsert)
		if IsUniqueViolation(err) {
			return apperr.Duplicate(apperr.One("planNo", "DUPLICATE_VALUE"))
		}
		if err != nil {
			return err
		}
		if err := q.InsertInboundPlanLines(ctx, planID, in.Lines); err != nil {
			return err
		}
		plan, err = loadInboundPlan(ctx, q, planID)
		return err
	})
	return plan, err
}

func loadInboundPlan(ctx context.Context, q Queries, planID int64) (model.InboundPlan, error) {
	plan, err := q.GetInboundPlan(ctx, planID)
	if err != nil {
		return plan, err
	}
	lines, err := q.InboundPlanLines(ctx, planID)
	if err != nil {
		return plan, err
	}
	if lines == nil {
		lines = []model.InboundPlanLine{}
	}
	plan.Lines = lines
	return plan, nil
}

// ReceiptLine は A12 の明細（検証済み）。
type ReceiptLine struct {
	LineNo       int64
	Qty          int64
	LocationCode string
}

// Receive は A12 入荷実績登録。planID が nil なら存在しない ID として扱う。
func (s *Service) Receive(ctx context.Context, p *auth.Principal, planID *int64, lines []ReceiptLine, now time.Time) (model.InboundPlan, error) {
	if planID == nil {
		return model.InboundPlan{}, apperr.NotFound()
	}
	var plan model.InboundPlan
	err := s.tx(ctx, func(q Queries) error {
		head, err := q.LockInboundPlan(ctx, *planID)
		if err != nil {
			return err
		}
		if head == nil {
			return apperr.NotFound()
		}
		if err := checkWarehouse(p, head.WarehouseID); err != nil {
			return err
		}
		if head.Status != "PLANNED" && head.Status != "RECEIVING" {
			return apperr.InvalidStatus()
		}
		planLines, err := q.InboundPlanLinesRaw(ctx, *planID)
		if err != nil {
			return err
		}
		byLineNo := make(map[int64]*PlanLine, len(planLines))
		for i := range planLines {
			byLineNo[planLines[i].LineNo] = &planLines[i]
		}
		codes := make([]string, len(lines))
		for i, l := range lines {
			codes[i] = l.LocationCode
		}
		locs, err := q.LocationsByCodes(ctx, head.WarehouseID, uniqueString(codes))
		if err != nil {
			return err
		}
		locByCode := make(map[string]LocationRow, len(locs))
		for _, l := range locs {
			locByCode[l.LocationCode] = l
		}

		var details []apperr.Detail
		for i, l := range lines {
			if byLineNo[l.LineNo] == nil {
				details = append(details, apperr.Detail{Field: fmt.Sprintf("lines[%d].lineNo", i), Reason: "INVALID_REFERENCE"})
			}
			if loc, ok := locByCode[l.LocationCode]; !ok || !loc.IsActive {
				details = append(details, apperr.Detail{Field: fmt.Sprintf("lines[%d].locationCode", i), Reason: "INVALID_REFERENCE"})
			}
		}
		if len(details) > 0 {
			return apperr.InvalidReference(details)
		}
		for i, l := range lines {
			pl := byLineNo[l.LineNo]
			if pl.ReceivedQty+l.Qty > pl.PlannedQty {
				details = append(details, apperr.Detail{Field: fmt.Sprintf("lines[%d].qty", i), Reason: "RULE_VIOLATION"})
			}
		}
		if len(details) > 0 {
			return apperr.RuleViolation(details)
		}

		// 在庫キー（location_id, item_id, lot_no, expiry_date）の昇順、同じなら lineNo の昇順
		order := make([]int, len(lines))
		for i := range order {
			order[i] = i
		}
		sort.SliceStable(order, func(a, b int) bool {
			la, lb := lines[order[a]], lines[order[b]]
			pa, pb := byLineNo[la.LineNo], byLineNo[lb.LineNo]
			if x, y := locByCode[la.LocationCode].LocationID, locByCode[lb.LocationCode].LocationID; x != y {
				return x < y
			}
			if pa.ItemID != pb.ItemID {
				return pa.ItemID < pb.ItemID
			}
			if pa.LotNo != pb.LotNo {
				return pa.LotNo < pb.LotNo
			}
			if c := compareDateNullsFirst(pa.ExpiryDate, pb.ExpiryDate); c != 0 {
				return c < 0
			}
			return la.LineNo < lb.LineNo
		})
		for _, idx := range order {
			l := lines[idx]
			pl := byLineNo[l.LineNo]
			loc := locByCode[l.LocationCode]
			invID, err := q.ReceiveInventory(ctx, InventoryReceive{
				WarehouseID: head.WarehouseID, LocationID: loc.LocationID, OwnerID: head.OwnerID, ItemID: pl.ItemID,
				LotNo: pl.LotNo, ExpiryDate: pl.ExpiryDate, Qty: l.Qty, Now: now,
			})
			if err != nil {
				return err
			}
			if err := q.InsertReceiveTxn(ctx, Txn{
				WarehouseID: head.WarehouseID, OwnerID: head.OwnerID, ItemID: pl.ItemID, LocationID: loc.LocationID,
				InventoryID: invID, LotNo: pl.LotNo, ExpiryDate: pl.ExpiryDate, Qty: l.Qty, RefID: planID,
				UserID: p.UserID, OccurredAt: now,
			}); err != nil {
				return err
			}
			if err := q.AddReceivedQty(ctx, pl.InboundPlanLineID, l.Qty); err != nil {
				return err
			}
			pl.ReceivedQty += l.Qty
		}
		status := "COMPLETED"
		for _, pl := range planLines {
			if pl.ReceivedQty != pl.PlannedQty {
				status = "RECEIVING"
				break
			}
		}
		if err := q.UpdateInboundPlanStatus(ctx, *planID, status, now); err != nil {
			return err
		}
		plan, err = loadInboundPlan(ctx, q, *planID)
		return err
	})
	return plan, err
}
