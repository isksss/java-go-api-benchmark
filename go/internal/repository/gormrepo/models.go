package gormrepo

import "time"

// テーブルと1対1のモデル（docs/02 の DDL）。主キーは IDENTITY（GORM の既定の自動採番）。
// created_at・updated_at はリクエスト受付時刻を明示的に入れるので、GORM の自動設定は切る。

type Warehouse struct {
	WarehouseID   int64 `gorm:"primaryKey"`
	WarehouseCode string
	WarehouseName string
	CreatedAt     time.Time `gorm:"autoCreateTime:false"`
	UpdatedAt     time.Time `gorm:"autoUpdateTime:false"`
}

type Owner struct {
	OwnerID   int64 `gorm:"primaryKey"`
	OwnerCode string
	OwnerName string
	CreatedAt time.Time `gorm:"autoCreateTime:false"`
	UpdatedAt time.Time `gorm:"autoUpdateTime:false"`
}

type Location struct {
	LocationID   int64 `gorm:"primaryKey"`
	WarehouseID  int64
	ZoneID       int64
	LocationCode string
	LocationType string
	IsActive     bool
	CreatedAt    time.Time `gorm:"autoCreateTime:false"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime:false"`
}

type User struct {
	UserID       int64 `gorm:"primaryKey"`
	LoginID      string
	PasswordHash string
	UserName     string
	Role         string
	IsActive     bool
	CreatedAt    time.Time `gorm:"autoCreateTime:false"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime:false"`
}

type UserWarehouse struct {
	UserID      int64 `gorm:"primaryKey;autoIncrement:false"`
	WarehouseID int64 `gorm:"primaryKey;autoIncrement:false"`
}

type Item struct {
	ItemID        int64 `gorm:"primaryKey"`
	OwnerID       int64
	SkuCode       string
	ItemName      string
	JanCode       *string
	CategoryCode  string
	UnitPrice     string // numeric(12,2)
	WeightG       int32
	LotManaged    bool
	ExpiryManaged bool
	Status        string
	Version       int32
	CreatedAt     time.Time `gorm:"autoCreateTime:false"`
	UpdatedAt     time.Time `gorm:"autoUpdateTime:false"`
}

type Inventory struct {
	InventoryID  int64 `gorm:"primaryKey"`
	WarehouseID  int64
	LocationID   int64
	OwnerID      int64
	ItemID       int64
	LotNo        string
	ExpiryDate   *time.Time `gorm:"type:date"`
	Status       string
	OnHandQty    int32
	AllocatedQty int32
	Version      int32
	CreatedAt    time.Time `gorm:"autoCreateTime:false"`
	UpdatedAt    time.Time `gorm:"autoUpdateTime:false"`

	Location Location `gorm:"foreignKey:LocationID;references:LocationID"`
	Item     Item     `gorm:"foreignKey:ItemID;references:ItemID"`
}

type InventoryTransaction struct {
	TxnID       int64 `gorm:"primaryKey"`
	WarehouseID int64
	OwnerID     int64
	ItemID      int64
	LocationID  int64
	InventoryID int64
	LotNo       string
	ExpiryDate  *time.Time `gorm:"type:date"`
	TxnType     string
	Qty         int32
	RefType     *string
	RefID       *int64
	UserID      int64
	OccurredAt  time.Time

	Location Location `gorm:"foreignKey:LocationID;references:LocationID"`
}

type InboundPlan struct {
	InboundPlanID int64 `gorm:"primaryKey"`
	WarehouseID   int64
	OwnerID       int64
	PlanNo        string
	SupplierName  string
	PlannedDate   time.Time `gorm:"type:date"`
	Status        string
	Version       int32
	CreatedBy     int64
	CreatedAt     time.Time `gorm:"autoCreateTime:false"`
	UpdatedAt     time.Time `gorm:"autoUpdateTime:false"`
}

type InboundPlanLine struct {
	InboundPlanLineID int64 `gorm:"primaryKey"`
	InboundPlanID     int64
	LineNo            int32
	ItemID            int64
	LotNo             string
	ExpiryDate        *time.Time `gorm:"type:date"`
	PlannedQty        int32
	ReceivedQty       int32

	Item Item `gorm:"foreignKey:ItemID;references:ItemID"`
}

type OutboundOrder struct {
	OutboundOrderID   int64 `gorm:"primaryKey"`
	WarehouseID       int64
	OwnerID           int64
	OrderNo           string
	RequestedShipDate time.Time `gorm:"type:date"`
	Priority          int16
	ShipToName        string
	ShipToPostalCode  string
	ShipToPrefecture  string
	ShipToAddress     string
	ShipToPhone       string
	Status            string
	AllocatedAt       *time.Time
	ShippedAt         *time.Time
	CancelledAt       *time.Time
	Version           int32
	CreatedBy         int64
	CreatedAt         time.Time `gorm:"autoCreateTime:false"`
	UpdatedAt         time.Time `gorm:"autoUpdateTime:false"`
}

type OutboundOrderLine struct {
	OutboundOrderLineID int64 `gorm:"primaryKey"`
	OutboundOrderID     int64
	LineNo              int32
	ItemID              int64
	OrderedQty          int32
	AllocatedQty        int32
	ShippedQty          int32

	Item Item `gorm:"foreignKey:ItemID;references:ItemID"`
}

type Allocation struct {
	AllocationID        int64 `gorm:"primaryKey"`
	OutboundOrderLineID int64
	InventoryID         int64
	Qty                 int32
	CreatedAt           time.Time `gorm:"autoCreateTime:false"`

	Inventory Inventory `gorm:"foreignKey:InventoryID;references:InventoryID"`
}
