package io.github.isksss.swms.service;

import java.time.Instant;
import java.time.LocalDate;
import java.util.List;

import io.github.isksss.swms.model.Allocation;
import io.github.isksss.swms.model.ShipTo;

/**
 * service と repository（{@link Queries}）のあいだで受け渡す値。
 * 日付は {@link LocalDate}、日時は {@link Instant}（UTC）。lot_no は DB と同じく「無し」を '' で表す。
 */
public final class Rows {

    private Rows() {
    }

    public record UserAuth(long userId, String passwordHash, String role, boolean isActive) {
    }

    /** A05 の条件。keyword はエスケープ済み。 */
    public record ItemFilter(long ownerId, String keyword, String status) {
    }

    /** A08 の条件。locationCode はエスケープ済み。null は条件なし。 */
    public record InventoryFilter(long warehouseId, Long ownerId, Long itemId, String locationCode, String lotNo,
            String status, LocalDate expiryBefore, boolean includeZero) {
    }

    /** A10 の条件。from 以上 to 未満。 */
    public record TxnFilter(long itemId, long warehouseId, Instant from, Instant to) {
    }

    /** A17 の条件。orderNo はエスケープ済み。 */
    public record OrderFilter(long warehouseId, LocalDate dateFrom, LocalDate dateTo, Long ownerId, String status,
            String orderNo) {
    }

    /** Q16c の行。lineId で明細に振り分ける。 */
    public record AllocationView(long lineId, Allocation allocation) {
    }

    public record ItemInsert(long ownerId, String skuCode, String itemName, String janCode, String categoryCode,
            String unitPrice, long weightG, boolean lotManaged, boolean expiryManaged, Instant now) {
    }

    public record ItemUpdate(long itemId, String itemName, String janCode, String categoryCode, String unitPrice,
            long weightG, String status, long version, Instant now) {

        public ItemUpdate withItemId(long id) {
            return new ItemUpdate(id, itemName, janCode, categoryCode, unitPrice, weightG, status, version, now);
        }
    }

    public record ItemRef(long itemId, long ownerId, boolean lotManaged, boolean expiryManaged, String status) {
    }

    public record InboundPlanInsert(long warehouseId, long ownerId, String planNo, String supplierName,
            LocalDate plannedDate, long createdBy, Instant now) {
    }

    /** lotNo は無ければ ''。 */
    public record InboundLineInsert(long lineNo, long itemId, String lotNo, LocalDate expiryDate, long plannedQty) {
    }

    /** A11 の入力（検証済み）。 */
    public record InboundPlanCreate(InboundPlanInsert plan, List<InboundLineInsert> lines) {
    }

    public record PlanLock(long inboundPlanId, long warehouseId, long ownerId, String status) {
    }

    /** Q12b の行。receivedQty は入荷の処理中に加算する。 */
    public static final class PlanLine {
        public final long inboundPlanLineId;
        public final long lineNo;
        public final long itemId;
        public final String lotNo;
        public final LocalDate expiryDate;
        public final long plannedQty;
        public long receivedQty;

        public PlanLine(long inboundPlanLineId, long lineNo, long itemId, String lotNo, LocalDate expiryDate,
                long plannedQty, long receivedQty) {
            this.inboundPlanLineId = inboundPlanLineId;
            this.lineNo = lineNo;
            this.itemId = itemId;
            this.lotNo = lotNo;
            this.expiryDate = expiryDate;
            this.plannedQty = plannedQty;
            this.receivedQty = receivedQty;
        }
    }

    public record LocationRow(long locationId, String locationCode, boolean isActive) {
    }

    public record InventoryReceive(long warehouseId, long locationId, long ownerId, long itemId, String lotNo,
            LocalDate expiryDate, long qty, Instant now) {
    }

    /** 受払履歴1行。refId は無ければ null。 */
    public record Txn(long warehouseId, long ownerId, long itemId, long locationId, long inventoryId, String lotNo,
            LocalDate expiryDate, long qty, Long refId, long userId, Instant occurredAt) {
    }

    /** 在庫行のキー項目（Q13a・Q19c）。Q19c では status は null。 */
    public record InventoryKey(long inventoryId, long warehouseId, long locationId, long ownerId, long itemId,
            String lotNo, LocalDate expiryDate, String status) {

        public InventoryKey withLocationId(long id) {
            return new InventoryKey(inventoryId, warehouseId, id, ownerId, itemId, lotNo, expiryDate, status);
        }
    }

    public record InventoryQty(long inventoryId, long onHandQty, long allocatedQty) {
    }

    /** Q13c の結果。created が false なら既にあった（inventoryId は 0）。 */
    public record CreatedId(long inventoryId, boolean created) {
    }

    public record OrderInsert(long warehouseId, long ownerId, String orderNo, LocalDate requestedShipDate,
            long priority, ShipTo shipTo, long createdBy, Instant now) {
    }

    public record OrderLineInsert(long lineNo, long itemId, long orderedQty) {
    }

    /** A14 の入力（検証済み）。 */
    public record OrderCreate(OrderInsert order, List<OrderLineInsert> lines) {
    }

    public record OwnerOrderNo(long ownerId, String orderNo) {
    }

    /** Q18a・Q19a・Q20a の行。使わない項目は 0・null。 */
    public record OrderLock(long outboundOrderId, long warehouseId, long ownerId, LocalDate requestedShipDate,
            String status) {
    }

    public record Candidate(long inventoryId, long itemId, LocalDate expiryDate, String locationType,
            String locationCode, long onHandQty, long allocatedQty) {
    }

    public record AllocationRow(long allocationId, long inventoryId, long qty) {
    }

    /** A12 の明細（検証済み）。 */
    public record ReceiptLine(long lineNo, long qty, String locationCode) {
    }

    /** A13 の入力（検証済み）。 */
    public record MoveRequest(long inventoryId, String toLocationCode, long qty) {
    }

    /** ページングの指定。 */
    public record Paging(long page, long size) {

        public long offset() {
            return (page - 1) * size;
        }

        /** 明細の取得を省略するか（docs/03_API共通仕様.md のページング）。 */
        public boolean skip(long total) {
            return total == 0 || offset() >= total;
        }
    }
}
