// Package jsonx は API の JSON で使う日時・日付・金額の型を持つ。
package jsonx

import (
	"fmt"
	"math/big"
	"time"
)

// Timestamp は UTC・ミリ秒3桁固定で出力する日時（DBのマイクロ秒は切り捨てる）。
type Timestamp time.Time

const timestampLayout = "2006-01-02T15:04:05.000Z"

func (t Timestamp) MarshalJSON() ([]byte, error) {
	s := time.Time(t).UTC().Truncate(time.Millisecond).Format(timestampLayout)
	b := make([]byte, 0, len(s)+2)
	b = append(b, '"')
	b = append(b, s...)
	return append(b, '"'), nil
}

// TimestampPtr は NULL のとき nil を返す。
func TimestampPtr(t time.Time, valid bool) *Timestamp {
	if !valid {
		return nil
	}
	v := Timestamp(t)
	return &v
}

// Date は "YYYY-MM-DD" で出力する日付。時刻部分は使わない。
type Date time.Time

const DateLayout = "2006-01-02"

func (d Date) MarshalJSON() ([]byte, error) {
	s := time.Time(d).Format(DateLayout)
	b := make([]byte, 0, len(s)+2)
	b = append(b, '"')
	b = append(b, s...)
	return append(b, '"'), nil
}

func (d Date) Time() time.Time { return time.Time(d) }

func (d Date) String() string { return time.Time(d).Format(DateLayout) }

// DatePtr は NULL のとき nil を返す。
func DatePtr(t time.Time, valid bool) *Date {
	if !valid {
		return nil
	}
	v := Date(t)
	return &v
}

// ParseDate は "YYYY-MM-DD" を厳密に解釈する。
func ParseDate(s string) (Date, bool) {
	if len(s) != 10 {
		return Date{}, false
	}
	t, err := time.Parse(DateLayout, s)
	if err != nil {
		return Date{}, false
	}
	return Date(t), true
}

// FormatDecimal2 は整数部 n と指数 exp（10^exp 倍）の数値を小数2桁の文字列にする。
func FormatDecimal2(n *big.Int, exp int32) string {
	v := new(big.Int).Set(n)
	switch {
	case exp > -2:
		v.Mul(v, new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(exp+2)), nil))
	case exp < -2:
		// 小数2桁より細かい桁は切り捨てる（numeric(12,2) なので起きない）
		v.Quo(v, new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(-2-exp)), nil))
	}
	neg := v.Sign() < 0
	if neg {
		v.Neg(v)
	}
	s := v.String()
	for len(s) < 3 {
		s = "0" + s
	}
	out := s[:len(s)-2] + "." + s[len(s)-2:]
	if neg {
		out = "-" + out
	}
	return out
}

// NormalizeDecimal2 は検証済みの金額文字列（例: "1", "1.5"）を小数2桁にそろえる。
func NormalizeDecimal2(s string) string {
	intPart, frac := s, ""
	for i := 0; i < len(s); i++ {
		if s[i] == '.' {
			intPart, frac = s[:i], s[i+1:]
			break
		}
	}
	for len(frac) < 2 {
		frac += "0"
	}
	return fmt.Sprintf("%s.%s", intPart, frac)
}
