package io.github.isksss.swms.jpa.entity;

import java.time.Instant;
import java.time.LocalDate;

import jakarta.persistence.Column;
import jakarta.persistence.Entity;
import jakarta.persistence.FetchType;
import jakarta.persistence.GeneratedValue;
import jakarta.persistence.GenerationType;
import jakarta.persistence.Id;
import jakarta.persistence.JoinColumn;
import jakarta.persistence.ManyToOne;
import jakarta.persistence.Table;

/** 受払履歴（追記のみ）。 */
@Entity(name = "InventoryTransaction")
@Table(name = "inventory_transactions")
public class InventoryTransactionEntity {

    @Id
    @GeneratedValue(strategy = GenerationType.IDENTITY)
    @Column(name = "txn_id")
    private Long txnId;

    @Column(name = "warehouse_id")
    private long warehouseId;

    @Column(name = "owner_id")
    private long ownerId;

    @Column(name = "item_id")
    private long itemId;

    /** location_id の値（読み取り専用）。書き込みは location の関連で行う。 */
    @Column(name = "location_id", insertable = false, updatable = false)
    private long locationId;

    @ManyToOne(fetch = FetchType.LAZY, optional = false)
    @JoinColumn(name = "location_id")
    private LocationEntity location;

    @Column(name = "inventory_id")
    private long inventoryId;

    @Column(name = "lot_no")
    private String lotNo;

    @Column(name = "expiry_date")
    private LocalDate expiryDate;

    @Column(name = "txn_type")
    private String txnType;

    @Column(name = "qty")
    private int qty;

    @Column(name = "ref_type")
    private String refType;

    @Column(name = "ref_id")
    private Long refId;

    @Column(name = "user_id")
    private long userId;

    @Column(name = "occurred_at")
    private Instant occurredAt;

    protected InventoryTransactionEntity() {
    }

    /** location には {@code EntityManager#getReference} の参照を、locationId にはその ID を渡す。 */
    public InventoryTransactionEntity(long warehouseId, long ownerId, long itemId, long locationId,
            LocationEntity location, long inventoryId, String lotNo, LocalDate expiryDate, String txnType, int qty,
            String refType, Long refId, long userId, Instant occurredAt) {
        this.warehouseId = warehouseId;
        this.ownerId = ownerId;
        this.itemId = itemId;
        this.location = location;
        this.locationId = locationId;
        this.inventoryId = inventoryId;
        this.lotNo = lotNo;
        this.expiryDate = expiryDate;
        this.txnType = txnType;
        this.qty = qty;
        this.refType = refType;
        this.refId = refId;
        this.userId = userId;
        this.occurredAt = occurredAt;
    }

    public Long getTxnId() {
        return txnId;
    }

    public long getWarehouseId() {
        return warehouseId;
    }

    public long getOwnerId() {
        return ownerId;
    }

    public long getItemId() {
        return itemId;
    }

    public long getLocationId() {
        return locationId;
    }

    public LocationEntity getLocation() {
        return location;
    }

    public long getInventoryId() {
        return inventoryId;
    }

    public String getLotNo() {
        return lotNo;
    }

    public LocalDate getExpiryDate() {
        return expiryDate;
    }

    public String getTxnType() {
        return txnType;
    }

    public int getQty() {
        return qty;
    }

    public String getRefType() {
        return refType;
    }

    public Long getRefId() {
        return refId;
    }

    public long getUserId() {
        return userId;
    }

    public Instant getOccurredAt() {
        return occurredAt;
    }
}
