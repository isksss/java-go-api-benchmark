// Package model は API のレスポンスの形（docs/04_API詳細仕様.md）を持つ。
// フィールドの順番が JSON のキーの順番になる。
package model

import "github.com/isksss/java-go-api-benchmark/go/internal/jsonx"

type Item struct {
	ItemID        int64           `json:"itemId"`
	OwnerID       int64           `json:"ownerId"`
	SkuCode       string          `json:"skuCode"`
	ItemName      string          `json:"itemName"`
	JanCode       *string         `json:"janCode"`
	CategoryCode  string          `json:"categoryCode"`
	UnitPrice     string          `json:"unitPrice"`
	WeightG       int64           `json:"weightG"`
	LotManaged    bool            `json:"lotManaged"`
	ExpiryManaged bool            `json:"expiryManaged"`
	Status        string          `json:"status"`
	Version       int64           `json:"version"`
	CreatedAt     jsonx.Timestamp `json:"createdAt"`
	UpdatedAt     jsonx.Timestamp `json:"updatedAt"`
}

type Inventory struct {
	InventoryID  int64           `json:"inventoryId"`
	WarehouseID  int64           `json:"warehouseId"`
	LocationID   int64           `json:"locationId"`
	LocationCode string          `json:"locationCode"`
	OwnerID      int64           `json:"ownerId"`
	ItemID       int64           `json:"itemId"`
	SkuCode      string          `json:"skuCode"`
	ItemName     string          `json:"itemName"`
	LotNo        *string         `json:"lotNo"`
	ExpiryDate   *jsonx.Date     `json:"expiryDate"`
	Status       string          `json:"status"`
	OnHandQty    int64           `json:"onHandQty"`
	AllocatedQty int64           `json:"allocatedQty"`
	AvailableQty int64           `json:"availableQty"`
	UpdatedAt    jsonx.Timestamp `json:"updatedAt"`
}

type InventorySummary struct {
	ItemID            int64       `json:"itemId"`
	SkuCode           string      `json:"skuCode"`
	ItemName          string      `json:"itemName"`
	OnHandQty         int64       `json:"onHandQty"`
	AllocatedQty      int64       `json:"allocatedQty"`
	AvailableQty      int64       `json:"availableQty"`
	HoldQty           int64       `json:"holdQty"`
	DamagedQty        int64       `json:"damagedQty"`
	LocationCount     int64       `json:"locationCount"`
	NearestExpiryDate *jsonx.Date `json:"nearestExpiryDate"`
}

type Transaction struct {
	TxnID        int64           `json:"txnId"`
	TxnType      string          `json:"txnType"`
	Qty          int64           `json:"qty"`
	LocationCode string          `json:"locationCode"`
	LotNo        *string         `json:"lotNo"`
	ExpiryDate   *jsonx.Date     `json:"expiryDate"`
	RefType      *string         `json:"refType"`
	RefID        *int64          `json:"refId"`
	UserID       int64           `json:"userId"`
	OccurredAt   jsonx.Timestamp `json:"occurredAt"`
}

type InboundPlan struct {
	InboundPlanID int64             `json:"inboundPlanId"`
	WarehouseID   int64             `json:"warehouseId"`
	OwnerID       int64             `json:"ownerId"`
	PlanNo        string            `json:"planNo"`
	SupplierName  string            `json:"supplierName"`
	PlannedDate   jsonx.Date        `json:"plannedDate"`
	Status        string            `json:"status"`
	Version       int64             `json:"version"`
	Lines         []InboundPlanLine `json:"lines"`
	CreatedAt     jsonx.Timestamp   `json:"createdAt"`
	UpdatedAt     jsonx.Timestamp   `json:"updatedAt"`
}

type InboundPlanLine struct {
	InboundPlanLineID int64       `json:"inboundPlanLineId"`
	LineNo            int64       `json:"lineNo"`
	ItemID            int64       `json:"itemId"`
	SkuCode           string      `json:"skuCode"`
	LotNo             *string     `json:"lotNo"`
	ExpiryDate        *jsonx.Date `json:"expiryDate"`
	PlannedQty        int64       `json:"plannedQty"`
	ReceivedQty       int64       `json:"receivedQty"`
}

type OutboundOrder struct {
	OutboundOrderID   int64               `json:"outboundOrderId"`
	WarehouseID       int64               `json:"warehouseId"`
	OwnerID           int64               `json:"ownerId"`
	OrderNo           string              `json:"orderNo"`
	RequestedShipDate jsonx.Date          `json:"requestedShipDate"`
	Priority          int64               `json:"priority"`
	ShipTo            ShipTo              `json:"shipTo"`
	Status            string              `json:"status"`
	Version           int64               `json:"version"`
	Lines             []OutboundOrderLine `json:"lines"`
	AllocatedAt       *jsonx.Timestamp    `json:"allocatedAt"`
	ShippedAt         *jsonx.Timestamp    `json:"shippedAt"`
	CancelledAt       *jsonx.Timestamp    `json:"cancelledAt"`
	CreatedAt         jsonx.Timestamp     `json:"createdAt"`
	UpdatedAt         jsonx.Timestamp     `json:"updatedAt"`
}

type ShipTo struct {
	Name       string `json:"name"`
	PostalCode string `json:"postalCode"`
	Prefecture string `json:"prefecture"`
	Address    string `json:"address"`
	Phone      string `json:"phone"`
}

type OutboundOrderLine struct {
	OutboundOrderLineID int64        `json:"outboundOrderLineId"`
	LineNo              int64        `json:"lineNo"`
	ItemID              int64        `json:"itemId"`
	SkuCode             string       `json:"skuCode"`
	ItemName            string       `json:"itemName"`
	OrderedQty          int64        `json:"orderedQty"`
	AllocatedQty        int64        `json:"allocatedQty"`
	ShippedQty          int64        `json:"shippedQty"`
	Allocations         []Allocation `json:"allocations"`
}

type Allocation struct {
	AllocationID int64       `json:"allocationId"`
	InventoryID  int64       `json:"inventoryId"`
	LocationCode string      `json:"locationCode"`
	LotNo        *string     `json:"lotNo"`
	ExpiryDate   *jsonx.Date `json:"expiryDate"`
	Qty          int64       `json:"qty"`
}

type OutboundOrderSummary struct {
	OutboundOrderID   int64           `json:"outboundOrderId"`
	WarehouseID       int64           `json:"warehouseId"`
	OwnerID           int64           `json:"ownerId"`
	OrderNo           string          `json:"orderNo"`
	RequestedShipDate jsonx.Date      `json:"requestedShipDate"`
	Priority          int64           `json:"priority"`
	ShipToName        string          `json:"shipToName"`
	Status            string          `json:"status"`
	LineCount         int64           `json:"lineCount"`
	TotalOrderedQty   int64           `json:"totalOrderedQty"`
	CreatedAt         jsonx.Timestamp `json:"createdAt"`
}

// Page はページング形式のレスポンス。
type Page[T any] struct {
	Items      []T   `json:"items"`
	Page       int64 `json:"page"`
	Size       int64 `json:"size"`
	TotalCount int64 `json:"totalCount"`
}

type LoginResponse struct {
	AccessToken string `json:"accessToken"`
	TokenType   string `json:"tokenType"`
	ExpiresIn   int64  `json:"expiresIn"`
}

type MoveResponse struct {
	From Inventory `json:"from"`
	To   Inventory `json:"to"`
}

type BulkCreated struct {
	OutboundOrderID int64  `json:"outboundOrderId"`
	OrderNo         string `json:"orderNo"`
}

type BulkResponse struct {
	CreatedCount int64         `json:"createdCount"`
	Orders       []BulkCreated `json:"orders"`
}

type Health struct {
	Status string `json:"status"`
}

// LotNo は DB の ” を null にする。
func LotNo(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
