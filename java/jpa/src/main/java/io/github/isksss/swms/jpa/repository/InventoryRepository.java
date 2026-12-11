package io.github.isksss.swms.jpa.repository;

import java.util.List;

import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;

import io.github.isksss.swms.jpa.entity.InventoryEntity;

/** A09 は集計なので docs/05 の Q09a・Q09b と同じ文をネイティブクエリで発行する（docs/06）。 */
public interface InventoryRepository extends JpaRepository<InventoryEntity, Long> {

    @Query(nativeQuery = true, value = """
            SELECT count(DISTINCT item_id) FROM inventories
            WHERE warehouse_id = :warehouseId AND owner_id = :ownerId AND on_hand_qty > 0""")
    long countSummary(@Param("warehouseId") long warehouseId, @Param("ownerId") long ownerId);

    /**
     * 列は item_id, sku_code, item_name, on_hand_qty, allocated_qty, available_qty, hold_qty, damaged_qty,
     * location_count, nearest_expiry_date。
     */
    @Query(nativeQuery = true, value = """
            SELECT it.item_id, it.sku_code, it.item_name,
                   sum(i.on_hand_qty) AS on_hand_qty,
                   sum(i.allocated_qty) AS allocated_qty,
                   sum(CASE WHEN i.status = 'AVAILABLE' THEN i.on_hand_qty - i.allocated_qty ELSE 0 END) AS available_qty,
                   sum(CASE WHEN i.status = 'HOLD' THEN i.on_hand_qty ELSE 0 END) AS hold_qty,
                   sum(CASE WHEN i.status = 'DAMAGED' THEN i.on_hand_qty ELSE 0 END) AS damaged_qty,
                   count(DISTINCT i.location_id) AS location_count,
                   min(i.expiry_date) FILTER (WHERE i.status = 'AVAILABLE' AND i.on_hand_qty > i.allocated_qty) AS nearest_expiry_date
            FROM inventories i
            JOIN items it ON it.item_id = i.item_id
            WHERE i.warehouse_id = :warehouseId AND i.owner_id = :ownerId AND i.on_hand_qty > 0
            GROUP BY it.item_id, it.sku_code, it.item_name
            ORDER BY it.sku_code
            LIMIT :limit OFFSET :offset""")
    List<Object[]> searchSummary(@Param("warehouseId") long warehouseId, @Param("ownerId") long ownerId,
            @Param("limit") long limit, @Param("offset") long offset);
}
