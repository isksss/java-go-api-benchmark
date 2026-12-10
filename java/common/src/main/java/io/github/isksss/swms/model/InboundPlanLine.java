package io.github.isksss.swms.model;

import java.time.LocalDate;

/** 入荷予定の明細。 */
public record InboundPlanLine(
        long inboundPlanLineId,
        long lineNo,
        long itemId,
        String skuCode,
        String lotNo,
        LocalDate expiryDate,
        long plannedQty,
        long receivedQty) {
}
