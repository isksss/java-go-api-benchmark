package io.github.isksss.swms.model;

import java.time.LocalDate;

/** 引当。 */
public record Allocation(
        long allocationId,
        long inventoryId,
        String locationCode,
        String lotNo,
        LocalDate expiryDate,
        long qty) {
}
