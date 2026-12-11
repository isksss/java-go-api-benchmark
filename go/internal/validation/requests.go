package validation

import (
	"fmt"
	"net/url"
	"regexp"
	"time"

	"github.com/isksss/java-go-api-benchmark/go/internal/jsonx"
	"github.com/isksss/java-go-api-benchmark/go/internal/model"
	"github.com/isksss/java-go-api-benchmark/go/internal/service"
)

var (
	reSkuCode    = regexp.MustCompile(`^[A-Z0-9-]+$`)
	reJanCode    = regexp.MustCompile(`^[0-9]{13}$`)
	reCategory   = regexp.MustCompile(`^[A-Z0-9]+$`)
	reUnitPrice  = regexp.MustCompile(`^(0|[1-9][0-9]{0,9})(\.[0-9]{1,2})?$`)
	rePlanNo     = regexp.MustCompile(`^[A-Z0-9-]+$`)
	reLotNo      = regexp.MustCompile(`^[A-Za-z0-9-]+$`)
	reOrderNo    = regexp.MustCompile(`^[A-Za-z0-9-]+$`)
	rePostalCode = regexp.MustCompile(`^[0-9]{7}$`)
	rePhone      = regexp.MustCompile(`^[0-9-]{10,15}$`)
)

// ---------------------------------------------------------------
// A01 ログイン
// ---------------------------------------------------------------

type LoginRequest struct {
	LoginID  *string `json:"loginId"`
	Password *string `json:"password"`
}

func (r *LoginRequest) Validate() (loginID, password string, err error) {
	var c checker
	loginID, _ = c.str("loginId", r.LoginID, true, 50, nil)
	password, _ = c.str("password", r.Password, true, 72, nil)
	return loginID, password, c.err()
}

// ---------------------------------------------------------------
// A05 商品検索
// ---------------------------------------------------------------

func ItemSearch(v url.Values) (service.ItemFilter, service.Paging, error) {
	c := &checker{}
	q := query{v: v, c: c}
	var f service.ItemFilter
	f.OwnerID, _ = q.int("ownerId", true, 1, maxInt64)
	f.Keyword = escapePtr(q.strPtr("keyword", 50))
	f.Status = q.enumPtr("status", "ACTIVE", "INACTIVE")
	page, size := q.paging()
	return f, service.Paging{Page: page, Size: size}, c.err()
}

// ---------------------------------------------------------------
// A06 商品登録・A07 商品更新
// ---------------------------------------------------------------

type ItemCreateRequest struct {
	OwnerID       *int64  `json:"ownerId"`
	SkuCode       *string `json:"skuCode"`
	ItemName      *string `json:"itemName"`
	JanCode       *string `json:"janCode"`
	CategoryCode  *string `json:"categoryCode"`
	UnitPrice     *string `json:"unitPrice"`
	WeightG       *int64  `json:"weightG"`
	LotManaged    *bool   `json:"lotManaged"`
	ExpiryManaged *bool   `json:"expiryManaged"`
}

func (r *ItemCreateRequest) Validate(now time.Time) (service.ItemInsert, error) {
	var c checker
	var in service.ItemInsert
	in.OwnerID, _ = c.int("ownerId", r.OwnerID, true, 1, maxInt64)
	in.SkuCode, _ = c.str("skuCode", r.SkuCode, true, 30, reSkuCode)
	in.ItemName, _ = c.str("itemName", r.ItemName, true, 200, nil)
	if jan, ok := c.str("janCode", r.JanCode, false, 0, reJanCode); ok {
		in.JanCode = &jan
	}
	in.CategoryCode, _ = c.str("categoryCode", r.CategoryCode, true, 10, reCategory)
	if p, ok := c.str("unitPrice", r.UnitPrice, true, 0, reUnitPrice); ok {
		in.UnitPrice = jsonx.NormalizeDecimal2(p)
	}
	in.WeightG, _ = c.int("weightG", r.WeightG, true, 0, 1000000)
	in.LotManaged, _ = c.bool("lotManaged", r.LotManaged, true)
	in.ExpiryManaged, _ = c.bool("expiryManaged", r.ExpiryManaged, true)
	in.Now = now
	return in, c.err()
}

type ItemUpdateRequest struct {
	ItemName     *string `json:"itemName"`
	JanCode      *string `json:"janCode"`
	CategoryCode *string `json:"categoryCode"`
	UnitPrice    *string `json:"unitPrice"`
	WeightG      *int64  `json:"weightG"`
	Status       *string `json:"status"`
	Version      *int64  `json:"version"`
}

func (r *ItemUpdateRequest) Validate(now time.Time) (service.ItemUpdate, error) {
	var c checker
	var in service.ItemUpdate
	in.ItemName, _ = c.str("itemName", r.ItemName, true, 200, nil)
	if jan, ok := c.str("janCode", r.JanCode, false, 0, reJanCode); ok {
		in.JanCode = &jan
	}
	in.CategoryCode, _ = c.str("categoryCode", r.CategoryCode, true, 10, reCategory)
	if p, ok := c.str("unitPrice", r.UnitPrice, true, 0, reUnitPrice); ok {
		in.UnitPrice = jsonx.NormalizeDecimal2(p)
	}
	in.WeightG, _ = c.int("weightG", r.WeightG, true, 0, 1000000)
	in.Status, _ = c.enum("status", r.Status, true, "ACTIVE", "INACTIVE")
	in.Version, _ = c.int("version", r.Version, true, 0, maxInt32)
	in.Now = now
	return in, c.err()
}

// ---------------------------------------------------------------
// A08 在庫照会・A09 在庫サマリ・A10 受払履歴
// ---------------------------------------------------------------

func InventorySearch(v url.Values) (service.InventoryFilter, service.Paging, error) {
	c := &checker{}
	q := query{v: v, c: c}
	var f service.InventoryFilter
	f.WarehouseID, _ = q.int("warehouseId", true, 1, maxInt64)
	f.OwnerID = q.intPtr("ownerId", 1, maxInt64)
	f.ItemID = q.intPtr("itemId", 1, maxInt64)
	f.LocationCode = escapePtr(q.strPtr("locationCode", 20))
	f.LotNo = q.strPtr("lotNo", 20)
	f.Status = q.enumPtr("status", "AVAILABLE", "HOLD", "DAMAGED")
	if q.has("expiryBefore") {
		if d, ok := c.date("expiryBefore", q.raw("expiryBefore"), true); ok {
			f.ExpiryBefore = &d
		}
	}
	if q.has("includeZero") {
		switch s := *q.raw("includeZero"); s {
		case "true":
			f.IncludeZero = true
		case "false":
		case "":
			c.add("includeZero", reasonRequired)
		default:
			c.add("includeZero", reasonInvalidFormat)
		}
	}
	if !q.has("ownerId") && !q.has("itemId") && !q.has("locationCode") {
		c.add("itemId,locationCode,ownerId", reasonRequiredOneOf)
	}
	page, size := q.paging()
	return f, service.Paging{Page: page, Size: size}, c.err()
}

func SummarySearch(v url.Values) (warehouseID, ownerID int64, pg service.Paging, err error) {
	c := &checker{}
	q := query{v: v, c: c}
	warehouseID, _ = q.int("warehouseId", true, 1, maxInt64)
	ownerID, _ = q.int("ownerId", true, 1, maxInt64)
	pg.Page, pg.Size = q.paging()
	return warehouseID, ownerID, pg, c.err()
}

type TxnSearchParams struct {
	WarehouseID int64
	From, To    jsonx.Date
	Paging      service.Paging
}

func TransactionSearch(v url.Values) (TxnSearchParams, error) {
	c := &checker{}
	q := query{v: v, c: c}
	var p TxnSearchParams
	p.WarehouseID, _ = q.int("warehouseId", true, 1, maxInt64)
	from, okFrom := c.date("from", q.raw("from"), true)
	to, okTo := c.date("to", q.raw("to"), true)
	if okFrom && okTo && !withinDays(from, to, 31) {
		c.add("to", reasonOutOfRange)
	}
	p.From, p.To = from, to
	p.Paging.Page, p.Paging.Size = q.paging()
	return p, c.err()
}

// withinDays は from <= to かつ両端を含めて days 日以内か。
func withinDays(from, to jsonx.Date, days int) bool {
	if to.Time().Before(from.Time()) {
		return false
	}
	return !from.Time().AddDate(0, 0, days-1).Before(to.Time())
}

// ---------------------------------------------------------------
// A11 入荷予定登録・A12 入荷実績登録
// ---------------------------------------------------------------

type InboundPlanRequest struct {
	WarehouseID  *int64              `json:"warehouseId"`
	OwnerID      *int64              `json:"ownerId"`
	PlanNo       *string             `json:"planNo"`
	SupplierName *string             `json:"supplierName"`
	PlannedDate  *string             `json:"plannedDate"`
	Lines        *[]InboundLineInput `json:"lines"`
}

type InboundLineInput struct {
	LineNo     *int64  `json:"lineNo"`
	ItemID     *int64  `json:"itemId"`
	LotNo      *string `json:"lotNo"`
	ExpiryDate *string `json:"expiryDate"`
	PlannedQty *int64  `json:"plannedQty"`
}

func (r *InboundPlanRequest) Validate(userID int64, now time.Time) (service.InboundPlanCreate, error) {
	var c checker
	var in service.InboundPlanCreate
	in.WarehouseID, _ = c.int("warehouseId", r.WarehouseID, true, 1, maxInt64)
	in.OwnerID, _ = c.int("ownerId", r.OwnerID, true, 1, maxInt64)
	in.PlanNo, _ = c.str("planNo", r.PlanNo, true, 20, rePlanNo)
	in.SupplierName, _ = c.str("supplierName", r.SupplierName, true, 100, nil)
	in.PlannedDate, _ = c.date("plannedDate", r.PlannedDate, true)
	in.CreatedBy, in.Now = userID, now
	if r.Lines == nil {
		c.add("lines", reasonRequired)
	} else {
		lines := *r.Lines
		if len(lines) < 1 || len(lines) > 100 {
			c.add("lines", reasonOutOfRange)
		}
		seen := map[int64]bool{}
		for i, l := range lines {
			p := fmt.Sprintf("lines[%d].", i)
			var li service.InboundLineInsert
			var ok bool
			if li.LineNo, ok = c.int(p+"lineNo", l.LineNo, true, 1, 999); ok {
				if seen[li.LineNo] {
					c.add(p+"lineNo", reasonDuplicate)
				}
				seen[li.LineNo] = true
			}
			li.ItemID, _ = c.int(p+"itemId", l.ItemID, true, 1, maxInt64)
			li.LotNo, _ = c.str(p+"lotNo", l.LotNo, false, 20, reLotNo)
			if d, ok := c.date(p+"expiryDate", l.ExpiryDate, false); ok {
				li.ExpiryDate = &d
			}
			li.PlannedQty, _ = c.int(p+"plannedQty", l.PlannedQty, true, 1, 1000000)
			in.Lines = append(in.Lines, li)
		}
	}
	return in, c.err()
}

type ReceiptRequest struct {
	Lines *[]ReceiptLineInput `json:"lines"`
}

type ReceiptLineInput struct {
	LineNo       *int64  `json:"lineNo"`
	Qty          *int64  `json:"qty"`
	LocationCode *string `json:"locationCode"`
}

func (r *ReceiptRequest) Validate() ([]service.ReceiptLine, error) {
	var c checker
	var out []service.ReceiptLine
	if r.Lines == nil {
		c.add("lines", reasonRequired)
	} else {
		lines := *r.Lines
		if len(lines) < 1 || len(lines) > 100 {
			c.add("lines", reasonOutOfRange)
		}
		seen := map[int64]bool{}
		for i, l := range lines {
			p := fmt.Sprintf("lines[%d].", i)
			var rl service.ReceiptLine
			var ok bool
			if rl.LineNo, ok = c.int(p+"lineNo", l.LineNo, true, 1, 999); ok {
				if seen[rl.LineNo] {
					c.add(p+"lineNo", reasonDuplicate)
				}
				seen[rl.LineNo] = true
			}
			rl.Qty, _ = c.int(p+"qty", l.Qty, true, 1, 1000000)
			rl.LocationCode, _ = c.str(p+"locationCode", l.LocationCode, true, 20, nil)
			out = append(out, rl)
		}
	}
	return out, c.err()
}

// ---------------------------------------------------------------
// A13 ロケーション移動
// ---------------------------------------------------------------

type MoveRequest struct {
	InventoryID    *int64  `json:"inventoryId"`
	ToLocationCode *string `json:"toLocationCode"`
	Qty            *int64  `json:"qty"`
}

func (r *MoveRequest) Validate() (service.MoveRequest, error) {
	var c checker
	var in service.MoveRequest
	in.InventoryID, _ = c.int("inventoryId", r.InventoryID, true, 1, maxInt64)
	in.ToLocationCode, _ = c.str("toLocationCode", r.ToLocationCode, true, 20, nil)
	in.Qty, _ = c.int("qty", r.Qty, true, 1, 1000000)
	return in, c.err()
}

// ---------------------------------------------------------------
// A14 出荷指示登録・A15 一括登録・A17 検索
// ---------------------------------------------------------------

type OrderRequest struct {
	WarehouseID       *int64            `json:"warehouseId"`
	OwnerID           *int64            `json:"ownerId"`
	OrderNo           *string           `json:"orderNo"`
	RequestedShipDate *string           `json:"requestedShipDate"`
	Priority          *int64            `json:"priority"`
	ShipTo            *ShipToInput      `json:"shipTo"`
	Lines             *[]OrderLineInput `json:"lines"`
}

type ShipToInput struct {
	Name       *string `json:"name"`
	PostalCode *string `json:"postalCode"`
	Prefecture *string `json:"prefecture"`
	Address    *string `json:"address"`
	Phone      *string `json:"phone"`
}

type OrderLineInput struct {
	LineNo     *int64 `json:"lineNo"`
	ItemID     *int64 `json:"itemId"`
	OrderedQty *int64 `json:"orderedQty"`
}

// orderNoOK は orderNo が検証を通ったか（一括登録の重複判定用）。
func (r *OrderRequest) validate(c *checker, prefix string, userID int64, now time.Time) (service.OrderCreate, bool) {
	var in service.OrderCreate
	var orderNoOK bool
	in.WarehouseID, _ = c.int(prefix+"warehouseId", r.WarehouseID, true, 1, maxInt64)
	in.OwnerID, _ = c.int(prefix+"ownerId", r.OwnerID, true, 1, maxInt64)
	in.OrderNo, orderNoOK = c.str(prefix+"orderNo", r.OrderNo, true, 30, reOrderNo)
	in.RequestedShipDate, _ = c.date(prefix+"requestedShipDate", r.RequestedShipDate, true)
	in.Priority = 5
	if r.Priority != nil {
		in.Priority, _ = c.int(prefix+"priority", r.Priority, true, 1, 9)
	}
	if r.ShipTo == nil {
		c.add(prefix+"shipTo", reasonRequired)
	} else {
		s := r.ShipTo
		p := prefix + "shipTo."
		var st model.ShipTo
		st.Name, _ = c.str(p+"name", s.Name, true, 100, nil)
		st.PostalCode, _ = c.str(p+"postalCode", s.PostalCode, true, 0, rePostalCode)
		st.Prefecture, _ = c.str(p+"prefecture", s.Prefecture, true, 10, nil)
		st.Address, _ = c.str(p+"address", s.Address, true, 200, nil)
		st.Phone, _ = c.str(p+"phone", s.Phone, true, 0, rePhone)
		in.ShipTo = st
	}
	if r.Lines == nil {
		c.add(prefix+"lines", reasonRequired)
	} else {
		lines := *r.Lines
		if len(lines) < 1 || len(lines) > 50 {
			c.add(prefix+"lines", reasonOutOfRange)
		}
		seenLine := map[int64]bool{}
		seenItem := map[int64]bool{}
		for i, l := range lines {
			p := fmt.Sprintf("%slines[%d].", prefix, i)
			var li service.OrderLineInsert
			var ok bool
			if li.LineNo, ok = c.int(p+"lineNo", l.LineNo, true, 1, 999); ok {
				if seenLine[li.LineNo] {
					c.add(p+"lineNo", reasonDuplicate)
				}
				seenLine[li.LineNo] = true
			}
			if li.ItemID, ok = c.int(p+"itemId", l.ItemID, true, 1, maxInt64); ok {
				if seenItem[li.ItemID] {
					c.add(p+"itemId", reasonDuplicate)
				}
				seenItem[li.ItemID] = true
			}
			li.OrderedQty, _ = c.int(p+"orderedQty", l.OrderedQty, true, 1, 100000)
			in.Lines = append(in.Lines, li)
		}
	}
	in.CreatedBy, in.Now = userID, now
	return in, orderNoOK && r.OwnerID != nil && *r.OwnerID >= 1
}

func (r *OrderRequest) Validate(userID int64, now time.Time) (service.OrderCreate, error) {
	var c checker
	in, _ := r.validate(&c, "", userID, now)
	return in, c.err()
}

type BulkOrderRequest struct {
	Orders *[]OrderRequest `json:"orders"`
}

func (r *BulkOrderRequest) Validate(userID int64, now time.Time) ([]service.OrderCreate, error) {
	var c checker
	var out []service.OrderCreate
	if r.Orders == nil {
		c.add("orders", reasonRequired)
		return nil, c.err()
	}
	orders := *r.Orders
	if len(orders) < 1 || len(orders) > 100 {
		c.add("orders", reasonOutOfRange)
	}
	seen := map[service.OwnerOrderNo]bool{}
	for i := range orders {
		prefix := fmt.Sprintf("orders[%d].", i)
		in, keyOK := orders[i].validate(&c, prefix, userID, now)
		if keyOK {
			k := service.OwnerOrderNo{OwnerID: in.OwnerID, OrderNo: in.OrderNo}
			if seen[k] {
				c.add(prefix+"orderNo", reasonDuplicate)
			}
			seen[k] = true
		}
		out = append(out, in)
	}
	return out, c.err()
}

func OrderSearch(v url.Values) (service.OrderFilter, service.Paging, error) {
	c := &checker{}
	q := query{v: v, c: c}
	var f service.OrderFilter
	f.WarehouseID, _ = q.int("warehouseId", true, 1, maxInt64)
	from, okFrom := c.date("shipDateFrom", q.raw("shipDateFrom"), true)
	to, okTo := c.date("shipDateTo", q.raw("shipDateTo"), true)
	if okFrom && okTo && !withinDays(from, to, 7) {
		c.add("shipDateTo", reasonOutOfRange)
	}
	f.DateFrom, f.DateTo = from, to
	f.OwnerID = q.intPtr("ownerId", 1, maxInt64)
	f.Status = q.enumPtr("status", "RECEIVED", "ALLOCATED", "SHIPPED", "CANCELLED")
	f.OrderNo = escapePtr(q.strPtr("orderNo", 30))
	page, size := q.paging()
	return f, service.Paging{Page: page, Size: size}, c.err()
}
