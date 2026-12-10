package io.github.isksss.swms.model;

import java.time.LocalDate;

/** 在庫サマリの1行（A09）。 */
public record InventorySummary(
        long itemId,
        String skuCode,
        String itemName,
        long onHandQty,
        long allocatedQty,
        long availableQty,
        long holdQty,
        long damagedQty,
        long locationCount,
        LocalDate nearestExpiryDate) {
}
