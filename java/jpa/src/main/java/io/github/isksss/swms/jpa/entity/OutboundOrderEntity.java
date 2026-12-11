package io.github.isksss.swms.jpa.entity;

import java.time.Instant;
import java.time.LocalDate;

import jakarta.persistence.Column;
import jakarta.persistence.Entity;
import jakarta.persistence.GeneratedValue;
import jakarta.persistence.GenerationType;
import jakarta.persistence.Id;
import jakarta.persistence.Table;

@Entity(name = "OutboundOrder")
@Table(name = "outbound_orders")
public class OutboundOrderEntity {

    @Id
    @GeneratedValue(strategy = GenerationType.IDENTITY)
    @Column(name = "outbound_order_id")
    private Long outboundOrderId;

    @Column(name = "warehouse_id")
    private long warehouseId;

    @Column(name = "owner_id")
    private long ownerId;

    @Column(name = "order_no")
    private String orderNo;

    @Column(name = "requested_ship_date")
    private LocalDate requestedShipDate;

    @Column(name = "priority")
    private short priority;

    @Column(name = "ship_to_name")
    private String shipToName;

    @Column(name = "ship_to_postal_code")
    private String shipToPostalCode;

    @Column(name = "ship_to_prefecture")
    private String shipToPrefecture;

    @Column(name = "ship_to_address")
    private String shipToAddress;

    @Column(name = "ship_to_phone")
    private String shipToPhone;

    @Column(name = "status")
    private String status;

    @Column(name = "allocated_at")
    private Instant allocatedAt;

    @Column(name = "shipped_at")
    private Instant shippedAt;

    @Column(name = "cancelled_at")
    private Instant cancelledAt;

    @Column(name = "version")
    private int version;

    @Column(name = "created_by")
    private long createdBy;

    @Column(name = "created_at")
    private Instant createdAt;

    @Column(name = "updated_at")
    private Instant updatedAt;

    protected OutboundOrderEntity() {
    }

    public OutboundOrderEntity(long warehouseId, long ownerId, String orderNo, LocalDate requestedShipDate,
            short priority, String shipToName, String shipToPostalCode, String shipToPrefecture,
            String shipToAddress, String shipToPhone, String status, long createdBy, Instant now) {
        this.warehouseId = warehouseId;
        this.ownerId = ownerId;
        this.orderNo = orderNo;
        this.requestedShipDate = requestedShipDate;
        this.priority = priority;
        this.shipToName = shipToName;
        this.shipToPostalCode = shipToPostalCode;
        this.shipToPrefecture = shipToPrefecture;
        this.shipToAddress = shipToAddress;
        this.shipToPhone = shipToPhone;
        this.status = status;
        this.version = 0;
        this.createdBy = createdBy;
        this.createdAt = now;
        this.updatedAt = now;
    }

    /** 引当済みにする（allocated_at = now、version + 1、updated_at = now）。 */
    public void markAllocated(Instant now) {
        this.status = "ALLOCATED";
        this.allocatedAt = now;
        touch(now);
    }

    /** 出荷済みにする（shipped_at = now、version + 1、updated_at = now）。 */
    public void markShipped(Instant now) {
        this.status = "SHIPPED";
        this.shippedAt = now;
        touch(now);
    }

    /** 取消済みにする（cancelled_at = now、version + 1、updated_at = now）。 */
    public void markCancelled(Instant now) {
        this.status = "CANCELLED";
        this.cancelledAt = now;
        touch(now);
    }

    private void touch(Instant now) {
        this.version++;
        this.updatedAt = now;
    }

    public Long getOutboundOrderId() {
        return outboundOrderId;
    }

    public long getWarehouseId() {
        return warehouseId;
    }

    public long getOwnerId() {
        return ownerId;
    }

    public String getOrderNo() {
        return orderNo;
    }

    public LocalDate getRequestedShipDate() {
        return requestedShipDate;
    }

    public short getPriority() {
        return priority;
    }

    public String getShipToName() {
        return shipToName;
    }

    public String getShipToPostalCode() {
        return shipToPostalCode;
    }

    public String getShipToPrefecture() {
        return shipToPrefecture;
    }

    public String getShipToAddress() {
        return shipToAddress;
    }

    public String getShipToPhone() {
        return shipToPhone;
    }

    public String getStatus() {
        return status;
    }

    public Instant getAllocatedAt() {
        return allocatedAt;
    }

    public Instant getShippedAt() {
        return shippedAt;
    }

    public Instant getCancelledAt() {
        return cancelledAt;
    }

    public int getVersion() {
        return version;
    }

    public long getCreatedBy() {
        return createdBy;
    }

    public Instant getCreatedAt() {
        return createdAt;
    }

    public Instant getUpdatedAt() {
        return updatedAt;
    }
}
