package io.github.isksss.swms.jpa.entity;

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

@Entity(name = "InboundPlanLine")
@Table(name = "inbound_plan_lines")
public class InboundPlanLineEntity {

    @Id
    @GeneratedValue(strategy = GenerationType.IDENTITY)
    @Column(name = "inbound_plan_line_id")
    private Long inboundPlanLineId;

    @Column(name = "inbound_plan_id")
    private long inboundPlanId;

    @Column(name = "line_no")
    private int lineNo;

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

    @Column(name = "planned_qty")
    private int plannedQty;

    @Column(name = "received_qty")
    private int receivedQty;

    protected InboundPlanLineEntity() {
    }

    /** item には {@code EntityManager#getReference} の参照を、itemId にはその ID を渡す。 */
    public InboundPlanLineEntity(long inboundPlanId, int lineNo, long itemId, ItemEntity item, String lotNo,
            LocalDate expiryDate, int plannedQty) {
        this.inboundPlanId = inboundPlanId;
        this.lineNo = lineNo;
        this.item = item;
        this.itemId = itemId;
        this.lotNo = lotNo;
        this.expiryDate = expiryDate;
        this.plannedQty = plannedQty;
        this.receivedQty = 0;
    }

    public void addReceivedQty(int qty) {
        this.receivedQty += qty;
    }

    public Long getInboundPlanLineId() {
        return inboundPlanLineId;
    }

    public long getInboundPlanId() {
        return inboundPlanId;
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

    public String getLotNo() {
        return lotNo;
    }

    public LocalDate getExpiryDate() {
        return expiryDate;
    }

    public int getPlannedQty() {
        return plannedQty;
    }

    public int getReceivedQty() {
        return receivedQty;
    }
}
