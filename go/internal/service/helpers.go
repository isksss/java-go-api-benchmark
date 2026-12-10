package service

import (
	"context"

	"github.com/isksss/java-go-api-benchmark/go/internal/apperr"
	"github.com/isksss/java-go-api-benchmark/go/internal/jsonx"
)

type refResult struct {
	details []apperr.Detail // 倉庫・荷主の INVALID_REFERENCE
	items   map[int64]ItemRef
}

// itemOK は商品が存在し、荷主が一致し、ACTIVE かを返す。
func (r refResult) itemOK(itemID, ownerID int64) bool {
	it, ok := r.items[itemID]
	return ok && it.OwnerID == ownerID && it.Status == "ACTIVE"
}

// checkRefs は R01 → R02 → R03 を発行する。prefix は field の前に付ける文字列。
func checkRefs(ctx context.Context, q Queries, warehouseID, ownerID int64, itemIDs []int64, prefix string) (refResult, error) {
	var r refResult
	ok, err := q.WarehouseExists(ctx, warehouseID)
	if err != nil {
		return r, err
	}
	if !ok {
		r.details = append(r.details, apperr.Detail{Field: prefix + "warehouseId", Reason: "INVALID_REFERENCE"})
	}
	if ok, err = q.OwnerExists(ctx, ownerID); err != nil {
		return r, err
	}
	if !ok {
		r.details = append(r.details, apperr.Detail{Field: prefix + "ownerId", Reason: "INVALID_REFERENCE"})
	}
	items, err := q.ItemsForRef(ctx, itemIDs)
	if err != nil {
		return r, err
	}
	r.items = make(map[int64]ItemRef, len(items))
	for _, it := range items {
		r.items[it.ItemID] = it
	}
	return r, nil
}

// uniqueInt64 は重複を除く（最初に出た順）。
func uniqueInt64(v []int64) []int64 {
	seen := make(map[int64]struct{}, len(v))
	out := make([]int64, 0, len(v))
	for _, x := range v {
		if _, ok := seen[x]; !ok {
			seen[x] = struct{}{}
			out = append(out, x)
		}
	}
	return out
}

func uniqueString(v []string) []string {
	seen := make(map[string]struct{}, len(v))
	out := make([]string, 0, len(v))
	for _, x := range v {
		if _, ok := seen[x]; !ok {
			seen[x] = struct{}{}
			out = append(out, x)
		}
	}
	return out
}

// compareDateNullsFirst は NULL を先にして日付を比べる。
func compareDateNullsFirst(a, b *jsonx.Date) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return -1
	case b == nil:
		return 1
	}
	return a.Time().Compare(b.Time())
}

// compareDateNullsLast は NULL を後にして日付を比べる。
func compareDateNullsLast(a, b *jsonx.Date) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return 1
	case b == nil:
		return -1
	}
	return a.Time().Compare(b.Time())
}
