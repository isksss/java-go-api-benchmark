package io.github.isksss.swms.model;

import java.time.Instant;
import java.time.LocalDate;

/** 在庫（docs/04_API詳細仕様.md の Inventory）。 */
public record Inventory(
        long inventoryId,
        long warehouseId,
        long locationId,
        String locationCode,
        long ownerId,
        long itemId,
        String skuCode,
        String itemName,
        String lotNo,
        LocalDate expiryDate,
        String status,
        long onHandQty,
        long allocatedQty,
        long availableQty,
        Instant updatedAt) {

    /** DB の値から作る。lot_no の '' は null、availableQty は onHandQty - allocatedQty。 */
    public static Inventory of(long inventoryId, long warehouseId, long locationId, String locationCode, long ownerId,
            long itemId, String skuCode, String itemName, String lotNo, LocalDate expiryDate, String status,
            long onHandQty, long allocatedQty, Instant updatedAt) {
        return new Inventory(inventoryId, warehouseId, locationId, locationCode, ownerId, itemId, skuCode, itemName,
                Models.lotNo(lotNo), expiryDate, status, onHandQty, allocatedQty, onHandQty - allocatedQty, updatedAt);
    }
}
