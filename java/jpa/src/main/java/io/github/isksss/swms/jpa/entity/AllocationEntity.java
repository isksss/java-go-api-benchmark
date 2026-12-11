package io.github.isksss.swms.jpa.entity;

import java.time.Instant;

import jakarta.persistence.Column;
import jakarta.persistence.Entity;
import jakarta.persistence.FetchType;
import jakarta.persistence.GeneratedValue;
import jakarta.persistence.GenerationType;
import jakarta.persistence.Id;
import jakarta.persistence.JoinColumn;
import jakarta.persistence.ManyToOne;
import jakarta.persistence.Table;

@Entity(name = "Allocation")
@Table(name = "allocations")
public class AllocationEntity {

    @Id
    @GeneratedValue(strategy = GenerationType.IDENTITY)
    @Column(name = "allocation_id")
    private Long allocationId;

    @Column(name = "outbound_order_line_id")
    private long outboundOrderLineId;

    /** inventory_id の値（読み取り専用）。書き込みは inventory の関連で行う。 */
    @Column(name = "inventory_id", insertable = false, updatable = false)
    private long inventoryId;

    @ManyToOne(fetch = FetchType.LAZY, optional = false)
    @JoinColumn(name = "inventory_id")
    private InventoryEntity inventory;

    @Column(name = "qty")
    private int qty;

    @Column(name = "created_at")
    private Instant createdAt;

    protected AllocationEntity() {
    }

    /** inventory には {@code EntityManager#getReference} の参照を、inventoryId にはその ID を渡す。 */
    public AllocationEntity(long outboundOrderLineId, long inventoryId, InventoryEntity inventory, int qty,
            Instant createdAt) {
        this.outboundOrderLineId = outboundOrderLineId;
        this.inventory = inventory;
        this.inventoryId = inventoryId;
        this.qty = qty;
        this.createdAt = createdAt;
    }

    public Long getAllocationId() {
        return allocationId;
    }

    public long getOutboundOrderLineId() {
        return outboundOrderLineId;
    }

    public long getInventoryId() {
        return inventoryId;
    }

    public InventoryEntity getInventory() {
        return inventory;
    }

    public int getQty() {
        return qty;
    }

    public Instant getCreatedAt() {
        return createdAt;
    }
}
