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

/** 在庫行。数量の更新は行ロック（PESSIMISTIC_WRITE）で取得した行に対して行い、コミット時に UPDATE される。 */
@Entity(name = "Inventory")
@Table(name = "inventories")
public class InventoryEntity {

    @Id
    @GeneratedValue(strategy = GenerationType.IDENTITY)
    @Column(name = "inventory_id")
    private Long inventoryId;

    @Column(name = "warehouse_id")
    private long warehouseId;

    /** location_id の値（読み取り専用）。書き込みは location の関連で行う。 */
    @Column(name = "location_id", insertable = false, updatable = false)
    private long locationId;

    @ManyToOne(fetch = FetchType.LAZY, optional = false)
    @JoinColumn(name = "location_id")
    private LocationEntity location;

    @Column(name = "owner_id")
    private long ownerId;

    /** item_id の値（読み取り専用）。書き込みは item の関連で行う。 */
    @Column(name = "item_id", insertable = false, updatable = false)
    private long itemId;

    @ManyToOne(fetch = FetchType.LAZY, optional = false)
    @JoinColumn(name = "item_id")
    private ItemEntity item;

    /** ロット無しは ''。 */
    @Column(name = "lot_no")
    private String lotNo;

    @Column(name = "expiry_date")
    private LocalDate expiryDate;

    @Column(name = "status")
    private String status;

    @Column(name = "on_hand_qty")
    private int onHandQty;

    @Column(name = "allocated_qty")
    private int allocatedQty;

    @Column(name = "version")
    private int version;

    @Column(name = "created_at")
    private Instant createdAt;

    @Column(name = "updated_at")
    private Instant updatedAt;

    protected InventoryEntity() {
    }

    /** location・item には {@code EntityManager#getReference} の参照を、locationId・itemId にはその ID を渡す。 */
    public InventoryEntity(long warehouseId, long locationId, LocationEntity location, long ownerId, long itemId,
            ItemEntity item, String lotNo, LocalDate expiryDate, String status, int onHandQty, Instant now) {
        this.warehouseId = warehouseId;
        this.location = location;
        this.locationId = locationId;
        this.ownerId = ownerId;
        this.item = item;
        this.itemId = itemId;
        this.lotNo = lotNo;
        this.expiryDate = expiryDate;
        this.status = status;
        this.onHandQty = onHandQty;
        this.allocatedQty = 0;
        this.version = 0;
        this.createdAt = now;
        this.updatedAt = now;
    }

    /** 引当可能数・実在庫を変える（version + 1、updated_at = now）。 */
    public void addQty(int onHandDelta, int allocatedDelta, Instant now) {
        this.onHandQty += onHandDelta;
        this.allocatedQty += allocatedDelta;
        this.version++;
        this.updatedAt = now;
    }

    public Long getInventoryId() {
        return inventoryId;
    }

    public long getWarehouseId() {
        return warehouseId;
    }

    public long getLocationId() {
        return locationId;
    }

    public LocationEntity getLocation() {
        return location;
    }

    public long getOwnerId() {
        return ownerId;
    }

    public long getItemId() {
        return itemId;
    }

    public ItemEntity getItem() {
        return item;
    }

    public String getLotNo() {
        return lotNo;
    }

    public LocalDate getExpiryDate() {
        return expiryDate;
    }

    public String getStatus() {
        return status;
    }

    public int getOnHandQty() {
        return onHandQty;
    }

    public int getAllocatedQty() {
        return allocatedQty;
    }

    public int getVersion() {
        return version;
    }

    public Instant getCreatedAt() {
        return createdAt;
    }

    public Instant getUpdatedAt() {
        return updatedAt;
    }
}
