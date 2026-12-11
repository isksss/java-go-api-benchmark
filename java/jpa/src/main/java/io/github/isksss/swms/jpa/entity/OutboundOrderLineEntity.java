package io.github.isksss.swms.jpa.entity;

import jakarta.persistence.Column;
import jakarta.persistence.Entity;
import jakarta.persistence.FetchType;
import jakarta.persistence.GeneratedValue;
import jakarta.persistence.GenerationType;
import jakarta.persistence.Id;
import jakarta.persistence.JoinColumn;
import jakarta.persistence.ManyToOne;
import jakarta.persistence.Table;

@Entity(name = "OutboundOrderLine")
@Table(name = "outbound_order_lines")
public class OutboundOrderLineEntity {

    @Id
    @GeneratedValue(strategy = GenerationType.IDENTITY)
    @Column(name = "outbound_order_line_id")
    private Long outboundOrderLineId;

    @Column(name = "outbound_order_id")
    private long outboundOrderId;

    @Column(name = "line_no")
    private int lineNo;

    /** item_id の値（読み取り専用）。書き込みは item の関連で行う。 */
    @Column(name = "item_id", insertable = false, updatable = false)
    private long itemId;

    @ManyToOne(fetch = FetchType.LAZY, optional = false)
    @JoinColumn(name = "item_id")
    private ItemEntity item;

    @Column(name = "ordered_qty")
    private int orderedQty;

    @Column(name = "allocated_qty")
    private int allocatedQty;

    @Column(name = "shipped_qty")
    private int shippedQty;

    protected OutboundOrderLineEntity() {
    }

    /** item には {@code EntityManager#getReference} の参照を、itemId にはその ID を渡す。 */
    public OutboundOrderLineEntity(long outboundOrderId, int lineNo, long itemId, ItemEntity item, int orderedQty) {
        this.outboundOrderId = outboundOrderId;
        this.lineNo = lineNo;
        this.item = item;
        this.itemId = itemId;
        this.orderedQty = orderedQty;
        this.allocatedQty = 0;
        this.shippedQty = 0;
    }

    /** 全量引当なので allocated_qty = ordered_qty。 */
    public void allocateAll() {
        this.allocatedQty = orderedQty;
    }

    public Long getOutboundOrderLineId() {
        return outboundOrderLineId;
    }

    public long getOutboundOrderId() {
        return outboundOrderId;
    }

    public int getLineNo() {
        return lineNo;
    }

    public long getItemId() {
        return itemId;
    }

    public ItemEntity getItem() {
        return item;
    }

    public int getOrderedQty() {
        return orderedQty;
    }

    public int getAllocatedQty() {
        return allocatedQty;
    }

    public int getShippedQty() {
        return shippedQty;
    }
}
