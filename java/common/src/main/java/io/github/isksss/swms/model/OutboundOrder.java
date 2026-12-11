package io.github.isksss.swms.model;

import java.time.Instant;
import java.time.LocalDate;
import java.util.List;

/** 出荷指示（docs/04_API詳細仕様.md の OutboundOrder）。 */
public record OutboundOrder(
        long outboundOrderId,
        long warehouseId,
        long ownerId,
        String orderNo,
        LocalDate requestedShipDate,
        long priority,
        ShipTo shipTo,
        String status,
        long version,
        List<OutboundOrderLine> lines,
        Instant allocatedAt,
        Instant shippedAt,
        Instant cancelledAt,
        Instant createdAt,
        Instant updatedAt) {

    public OutboundOrder withLines(List<OutboundOrderLine> newLines) {
        return new OutboundOrder(outboundOrderId, warehouseId, ownerId, orderNo, requestedShipDate, priority, shipTo,
                status, version, newLines, allocatedAt, shippedAt, cancelledAt, createdAt, updatedAt);
    }
}
