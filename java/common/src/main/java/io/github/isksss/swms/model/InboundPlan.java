package io.github.isksss.swms.model;

import java.time.Instant;
import java.time.LocalDate;
import java.util.List;

/** 入荷予定（docs/04_API詳細仕様.md の InboundPlan）。 */
public record InboundPlan(
        long inboundPlanId,
        long warehouseId,
        long ownerId,
        String planNo,
        String supplierName,
        LocalDate plannedDate,
        String status,
        long version,
        List<InboundPlanLine> lines,
        Instant createdAt,
        Instant updatedAt) {

    public InboundPlan withLines(List<InboundPlanLine> newLines) {
        return new InboundPlan(inboundPlanId, warehouseId, ownerId, planNo, supplierName, plannedDate, status, version,
                newLines, createdAt, updatedAt);
    }
}
