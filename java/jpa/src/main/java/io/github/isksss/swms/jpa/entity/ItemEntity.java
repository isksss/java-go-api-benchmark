package io.github.isksss.swms.jpa.entity;

import java.math.BigDecimal;
import java.time.Instant;

import jakarta.persistence.Column;
import jakarta.persistence.Entity;
import jakarta.persistence.GeneratedValue;
import jakarta.persistence.GenerationType;
import jakarta.persistence.Id;
import jakarta.persistence.Table;

@Entity(name = "Item")
@Table(name = "items")
public class ItemEntity {

    @Id
    @GeneratedValue(strategy = GenerationType.IDENTITY)
    @Column(name = "item_id")
    private Long itemId;

    @Column(name = "owner_id")
    private long ownerId;

    @Column(name = "sku_code")
    private String skuCode;

    @Column(name = "item_name")
    private String itemName;

    @Column(name = "jan_code")
    private String janCode;

    @Column(name = "category_code")
    private String categoryCode;

    @Column(name = "unit_price", precision = 12, scale = 2)
    private BigDecimal unitPrice;

    @Column(name = "weight_g")
    private int weightG;

    @Column(name = "lot_managed")
    private boolean lotManaged;

    @Column(name = "expiry_managed")
    private boolean expiryManaged;

    @Column(name = "status")
    private String status;

    /** 楽観ロックの版。更新は仕様どおり WHERE version = ? の UPDATE で行う（{@code @Version} は使わない）。 */
    @Column(name = "version")
    private int version;

    @Column(name = "created_at")
    private Instant createdAt;

    @Column(name = "updated_at")
    private Instant updatedAt;

    protected ItemEntity() {
    }

    public ItemEntity(long ownerId, String skuCode, String itemName, String janCode, String categoryCode,
            BigDecimal unitPrice, int weightG, boolean lotManaged, boolean expiryManaged, String status, int version,
            Instant createdAt, Instant updatedAt) {
        this.ownerId = ownerId;
        this.skuCode = skuCode;
        this.itemName = itemName;
        this.janCode = janCode;
        this.categoryCode = categoryCode;
        this.unitPrice = unitPrice;
        this.weightG = weightG;
        this.lotManaged = lotManaged;
        this.expiryManaged = expiryManaged;
        this.status = status;
        this.version = version;
        this.createdAt = createdAt;
        this.updatedAt = updatedAt;
    }

    public Long getItemId() {
        return itemId;
    }

    public long getOwnerId() {
        return ownerId;
    }

    public String getSkuCode() {
        return skuCode;
    }

    public String getItemName() {
        return itemName;
    }

    public String getJanCode() {
        return janCode;
    }

    public String getCategoryCode() {
        return categoryCode;
    }

    public BigDecimal getUnitPrice() {
        return unitPrice;
    }

    public int getWeightG() {
        return weightG;
    }

    public boolean isLotManaged() {
        return lotManaged;
    }

    public boolean isExpiryManaged() {
        return expiryManaged;
    }

    public String getStatus() {
        return status;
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
