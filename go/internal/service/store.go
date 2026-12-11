package service

import (
	"context"
	"errors"
	"time"

	"github.com/isksss/java-go-api-benchmark/go/internal/jsonx"
	"github.com/isksss/java-go-api-benchmark/go/internal/model"
)

// Store は DB 接続とトランザクションの境界。実装は sqlc 版と GORM 版がある。
type Store interface {
	// Read は接続を1本取り、トランザクションを張らずに fn を実行する（自動コミット）。
	Read(ctx context.Context, fn func(q Queries) error) error
	// Tx は接続を1本取り、1つのトランザクションで fn を実行する。fn がエラーを返したらロールバックする。
	Tx(ctx context.Context, fn func(q Queries) error) error
}

// ErrPoolTimeout は DB 接続の取得待ちがタイムアウトしたことを表す。
var ErrPoolTimeout = errors.New("db pool acquire timeout")

// Queries は API が発行する問い合わせ。名前の先頭は docs/05_標準SQL.md の番号。
// 該当行が無いときは nil（または false）を返し、エラーにはしない。
type Queries interface {
	// 参照系
	FindUser(ctx context.Context, loginID string) (*UserAuth, error)                          // Q01a
	UserWarehouses(ctx context.Context, userID int64) ([]int64, error)                        // Q01b
	Ping(ctx context.Context) error                                                           // Q02
	GetItem(ctx context.Context, itemID int64) (*model.Item, error)                           // Q04
	CountItems(ctx context.Context, f ItemFilter) (int64, error)                              // Q05a
	SearchItems(ctx context.Context, f ItemFilter, limit, offset int64) ([]model.Item, error) // Q05b
	CountInventories(ctx context.Context, f InventoryFilter) (int64, error)                   // Q08a
	SearchInventories(ctx context.Context, f InventoryFilter, limit, offset int64) ([]model.Inventory, error)
	CountSummary(ctx context.Context, warehouseID, ownerID int64) (int64, error) // Q09a
	SearchSummary(ctx context.Context, warehouseID, ownerID, limit, offset int64) ([]model.InventorySummary, error)
	ItemExists(ctx context.Context, itemID int64) (bool, error) // Q07b・Q10a
	CountTransactions(ctx context.Context, f TxnFilter) (int64, error)
	SearchTransactions(ctx context.Context, f TxnFilter, limit, offset int64) ([]model.Transaction, error)
	GetOrder(ctx context.Context, orderID int64) (*model.OutboundOrder, error) // Q16a（lines は空）
	OrderLines(ctx context.Context, orderID int64) ([]model.OutboundOrderLine, error)
	OrderAllocations(ctx context.Context, orderID int64) ([]AllocationView, error)
	CountOrders(ctx context.Context, f OrderFilter) (int64, error)
	SearchOrders(ctx context.Context, f OrderFilter, limit, offset int64) ([]model.OutboundOrderSummary, error)

	// 商品
	OwnerExists(ctx context.Context, ownerID int64) (bool, error) // Q06a・R02
	InsertItem(ctx context.Context, in ItemInsert) (model.Item, error)
	UpdateItem(ctx context.Context, in ItemUpdate) (*model.Item, error)

	// 参照チェック
	WarehouseExists(ctx context.Context, warehouseID int64) (bool, error) // R01
	ItemsForRef(ctx context.Context, itemIDs []int64) ([]ItemRef, error)  // R03

	// 入荷
	InsertInboundPlan(ctx context.Context, in InboundPlanInsert) (int64, error)                     // Q11a
	InsertInboundPlanLines(ctx context.Context, planID int64, lines []InboundLineInsert) error      // Q11b
	GetInboundPlan(ctx context.Context, planID int64) (model.InboundPlan, error)                    // Q11c（lines は空）
	InboundPlanLines(ctx context.Context, planID int64) ([]model.InboundPlanLine, error)            // Q11d
	LockInboundPlan(ctx context.Context, planID int64) (*PlanLock, error)                           // Q12a
	InboundPlanLinesRaw(ctx context.Context, planID int64) ([]PlanLine, error)                      // Q12b
	LocationsByCodes(ctx context.Context, warehouseID int64, codes []string) ([]LocationRow, error) // Q12c
	ReceiveInventory(ctx context.Context, in InventoryReceive) (int64, error)                       // Q12d
	InsertReceiveTxn(ctx context.Context, t Txn) error                                              // Q12e
	AddReceivedQty(ctx context.Context, lineID int64, qty int64) error                              // Q12f
	UpdateInboundPlanStatus(ctx context.Context, planID int64, status string, now time.Time) error  // Q12g

	// 移動
	GetInventory(ctx context.Context, inventoryID int64) (*InventoryKey, error)                      // Q13a
	FindLocation(ctx context.Context, warehouseID int64, code string) (*LocationRow, error)          // Q13b
	CreateInventoryIfAbsent(ctx context.Context, k InventoryKey, now time.Time) (int64, bool, error) // Q13c
	FindInventoryByKey(ctx context.Context, k InventoryKey) (int64, error)                           // Q13d
	LockInventoryPair(ctx context.Context, id1, id2 int64) ([]InventoryQty, error)                   // Q13e
	AddOnHand(ctx context.Context, inventoryID int64, delta int64, now time.Time) error              // Q13f
	InsertMoveTxns(ctx context.Context, out Txn, in Txn) error                                       // Q13g
	InventoryPairView(ctx context.Context, id1, id2 int64) ([]model.Inventory, error)                // Q13h

	// 出荷
	InsertOrder(ctx context.Context, in OrderInsert) (int64, error)                                    // Q14a
	InsertOrderLines(ctx context.Context, orderID int64, lines []OrderLineInsert) error                // Q14b
	ExistingWarehouses(ctx context.Context, ids []int64) ([]int64, error)                              // Q15a
	ExistingOwners(ctx context.Context, ids []int64) ([]int64, error)                                  // Q15b
	ExistingOrderNos(ctx context.Context, ownerIDs []int64, orderNos []string) ([]OwnerOrderNo, error) // Q15c

	LockOrderForAllocate(ctx context.Context, orderID int64) (*OrderLock, error)                                               // Q18a
	LockCandidates(ctx context.Context, warehouseID, ownerID int64, itemIDs []int64, shipDate jsonx.Date) ([]Candidate, error) // Q18b
	AddAllocated(ctx context.Context, inventoryID int64, qty int64, now time.Time) error                                       // Q18c
	InsertAllocations(ctx context.Context, lineIDs, inventoryIDs []int64, qtys []int64, now time.Time) error                   // Q18d
	SetLineAllocated(ctx context.Context, lineID int64) error                                                                  // Q18e
	MarkAllocated(ctx context.Context, orderID int64, now time.Time) error                                                     // Q18f

	LockOrderForShip(ctx context.Context, orderID int64) (*OrderLock, error)               // Q19a
	OrderAllocationsForUpdate(ctx context.Context, orderID int64) ([]AllocationRow, error) // Q19b
	LockInventoriesForShip(ctx context.Context, ids []int64) ([]InventoryKey, error)       // Q19c
	ShipInventory(ctx context.Context, inventoryID int64, qty int64, now time.Time) error  // Q19d
	InsertShipTxn(ctx context.Context, t Txn) error                                        // Q19e
	SetShippedQty(ctx context.Context, orderID int64) error                                // Q19f
	MarkShipped(ctx context.Context, orderID int64, now time.Time) error                   // Q19g

	LockOrderForCancel(ctx context.Context, orderID int64) (*OrderLock, error)           // Q20a
	LockInventoryIDs(ctx context.Context, ids []int64) error                             // Q20b
	SubAllocated(ctx context.Context, inventoryID int64, qty int64, now time.Time) error // Q20c
	DeleteAllocations(ctx context.Context, orderID int64) error                          // Q20d
	ResetLineAllocated(ctx context.Context, orderID int64) error                         // Q20e
	MarkCancelled(ctx context.Context, orderID int64, now time.Time) error               // Q20f
}

type UserAuth struct {
	UserID       int64
	PasswordHash string
	Role         string
	IsActive     bool
}

type ItemFilter struct {
	OwnerID int64
	Keyword *string // エスケープ済み
	Status  *string
}

type InventoryFilter struct {
	WarehouseID  int64
	OwnerID      *int64
	ItemID       *int64
	LocationCode *string // エスケープ済み
	LotNo        *string
	Status       *string
	ExpiryBefore *jsonx.Date
	IncludeZero  bool
}

type TxnFilter struct {
	ItemID      int64
	WarehouseID int64
	From        time.Time
	To          time.Time
}

type OrderFilter struct {
	WarehouseID int64
	DateFrom    jsonx.Date
	DateTo      jsonx.Date
	OwnerID     *int64
	Status      *string
	OrderNo     *string // エスケープ済み
}

type AllocationView struct {
	LineID int64
	model.Allocation
}

type ItemInsert struct {
	OwnerID       int64
	SkuCode       string
	ItemName      string
	JanCode       *string
	CategoryCode  string
	UnitPrice     string
	WeightG       int64
	LotManaged    bool
	ExpiryManaged bool
	Now           time.Time
}

type ItemUpdate struct {
	ItemID       int64
	ItemName     string
	JanCode      *string
	CategoryCode string
	UnitPrice    string
	WeightG      int64
	Status       string
	Version      int64
	Now          time.Time
}

type ItemRef struct {
	ItemID        int64
	OwnerID       int64
	LotManaged    bool
	ExpiryManaged bool
	Status        string
}

type InboundPlanInsert struct {
	WarehouseID  int64
	OwnerID      int64
	PlanNo       string
	SupplierName string
	PlannedDate  jsonx.Date
	CreatedBy    int64
	Now          time.Time
}

type InboundLineInsert struct {
	LineNo     int64
	ItemID     int64
	LotNo      string // 無ければ ''
	ExpiryDate *jsonx.Date
	PlannedQty int64
}

type PlanLock struct {
	InboundPlanID int64
	WarehouseID   int64
	OwnerID       int64
	Status        string
}

type PlanLine struct {
	InboundPlanLineID int64
	LineNo            int64
	ItemID            int64
	LotNo             string
	ExpiryDate        *jsonx.Date
	PlannedQty        int64
	ReceivedQty       int64
}

type LocationRow struct {
	LocationID   int64
	LocationCode string
	IsActive     bool
}

type InventoryReceive struct {
	WarehouseID int64
	LocationID  int64
	OwnerID     int64
	ItemID      int64
	LotNo       string
	ExpiryDate  *jsonx.Date
	Qty         int64
	Now         time.Time
}

// Txn は受払履歴1行。
type Txn struct {
	WarehouseID int64
	OwnerID     int64
	ItemID      int64
	LocationID  int64
	InventoryID int64
	LotNo       string
	ExpiryDate  *jsonx.Date
	Qty         int64
	RefID       *int64
	UserID      int64
	OccurredAt  time.Time
}

// InventoryKey は在庫行のキー項目（Q13a・Q19c）。
type InventoryKey struct {
	InventoryID int64
	WarehouseID int64
	LocationID  int64
	OwnerID     int64
	ItemID      int64
	LotNo       string
	ExpiryDate  *jsonx.Date
	Status      string
}

type InventoryQty struct {
	InventoryID  int64
	OnHandQty    int64
	AllocatedQty int64
}

type OrderInsert struct {
	WarehouseID       int64
	OwnerID           int64
	OrderNo           string
	RequestedShipDate jsonx.Date
	Priority          int64
	ShipTo            model.ShipTo
	CreatedBy         int64
	Now               time.Time
}

type OrderLineInsert struct {
	LineNo     int64
	ItemID     int64
	OrderedQty int64
}

type OwnerOrderNo struct {
	OwnerID int64
	OrderNo string
}

type OrderLock struct {
	OutboundOrderID   int64
	WarehouseID       int64
	OwnerID           int64
	RequestedShipDate jsonx.Date
	Status            string
}

type Candidate struct {
	InventoryID  int64
	ItemID       int64
	ExpiryDate   *jsonx.Date
	LocationType string
	LocationCode string
	OnHandQty    int64
	AllocatedQty int64
}

type AllocationRow struct {
	AllocationID int64
	InventoryID  int64
	Qty          int64
}
