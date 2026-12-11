package io.github.isksss.swms.jpa.entity;

import java.time.Instant;
import java.time.LocalDate;

import jakarta.persistence.Column;
import jakarta.persistence.Entity;
import jakarta.persistence.GeneratedValue;
import jakarta.persistence.GenerationType;
import jakarta.persistence.Id;
import jakarta.persistence.Table;

@Entity(name = "InboundPlan")
@Table(name = "inbound_plans")
public class InboundPlanEntity {

    @Id
    @GeneratedValue(strategy = GenerationType.IDENTITY)
    @Column(name = "inbound_plan_id")
    private Long inboundPlanId;

    @Column(name = "warehouse_id")
    private long warehouseId;

    @Column(name = "owner_id")
    private long ownerId;

    @Column(name = "plan_no")
    private String planNo;

    @Column(name = "supplier_name")
    private String supplierName;

    @Column(name = "planned_date")
    private LocalDate plannedDate;

    @Column(name = "status")
    private String status;

    @Column(name = "version")
    private int version;

    @Column(name = "created_by")
    private long createdBy;

    @Column(name = "created_at")
    private Instant createdAt;

    @Column(name = "updated_at")
    private Instant updatedAt;

    protected InboundPlanEntity() {
    }

    public InboundPlanEntity(long warehouseId, long ownerId, String planNo, String supplierName,
            LocalDate plannedDate, String status, long createdBy, Instant now) {
        this.warehouseId = warehouseId;
        this.ownerId = ownerId;
        this.planNo = planNo;
        this.supplierName = supplierName;
        this.plannedDate = plannedDate;
        this.status = status;
        this.version = 0;
        this.createdBy = createdBy;
        this.createdAt = now;
        this.updatedAt = now;
    }

    /** 状態を変える（version + 1、updated_at = now）。 */
    public void changeStatus(String status, Instant now) {
        this.status = status;
        this.version++;
        this.updatedAt = now;
    }

    public Long getInboundPlanId() {
        return inboundPlanId;
    }

    public long getWarehouseId() {
        return warehouseId;
    }

    public long getOwnerId() {
        return ownerId;
    }

    public String getPlanNo() {
        return planNo;
    }

    public String getSupplierName() {
        return supplierName;
    }

    public LocalDate getPlannedDate() {
        return plannedDate;
    }

    public String getStatus() {
        return status;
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
