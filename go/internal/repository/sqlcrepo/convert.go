package sqlcrepo

import (
	"math/big"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"github.com/isksss/java-go-api-benchmark/go/internal/jsonx"
	"github.com/isksss/java-go-api-benchmark/go/internal/model"
	"github.com/isksss/java-go-api-benchmark/go/internal/repository/sqlcrepo/db"
)

func ts(t time.Time) pgtype.Timestamptz { return pgtype.Timestamptz{Time: t, Valid: true} }

func date(d jsonx.Date) pgtype.Date { return pgtype.Date{Time: d.Time(), Valid: true} }

func dateP(d *jsonx.Date) pgtype.Date {
	if d == nil {
		return pgtype.Date{}
	}
	return date(*d)
}

func fromDate(d pgtype.Date) *jsonx.Date { return jsonx.DatePtr(d.Time, d.Valid) }

func text(s *string) pgtype.Text {
	if s == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *s, Valid: true}
}

func fromText(t pgtype.Text) *string {
	if !t.Valid {
		return nil
	}
	return &t.String
}

func int8p(v *int64) pgtype.Int8 {
	if v == nil {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: *v, Valid: true}
}

func fromInt8(v pgtype.Int8) *int64 {
	if !v.Valid {
		return nil
	}
	return &v.Int64
}

func numeric(s string) (pgtype.Numeric, error) {
	var n pgtype.Numeric
	err := n.Scan(s)
	return n, err
}

func fromNumeric(n pgtype.Numeric) string {
	if !n.Valid || n.Int == nil {
		return "0.00"
	}
	return jsonx.FormatDecimal2(new(big.Int).Set(n.Int), n.Exp)
}

func toItem(r db.Item) model.Item {
	return model.Item{
		ItemID: r.ItemID, OwnerID: r.OwnerID, SkuCode: r.SkuCode, ItemName: r.ItemName,
		JanCode: fromText(r.JanCode), CategoryCode: r.CategoryCode, UnitPrice: fromNumeric(r.UnitPrice),
		WeightG: int64(r.WeightG), LotManaged: r.LotManaged, ExpiryManaged: r.ExpiryManaged,
		Status: r.Status, Version: int64(r.Version),
		CreatedAt: jsonx.Timestamp(r.CreatedAt), UpdatedAt: jsonx.Timestamp(r.UpdatedAt),
	}
}

func toInt32s(v []int64) []int32 {
	out := make([]int32, len(v))
	for i, x := range v {
		out[i] = int32(x)
	}
	return out
}
