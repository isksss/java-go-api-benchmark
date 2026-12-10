package io.github.isksss.swms.model;

import java.time.Instant;
import java.time.LocalDate;

/** 出荷指示検索の1行（A17）。 */
public record OutboundOrderSummary(
        long outboundOrderId,
        long warehouseId,
        long ownerId,
        String orderNo,
        LocalDate requestedShipDate,
        long priority,
        String shipToName,
        String status,
        long lineCount,
        long totalOrderedQty,
        Instant createdAt) {
}
