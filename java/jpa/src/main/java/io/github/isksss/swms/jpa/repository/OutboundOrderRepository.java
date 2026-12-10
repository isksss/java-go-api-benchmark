package io.github.isksss.swms.jpa.repository;

import java.time.LocalDate;
import java.util.List;

import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;

import io.github.isksss.swms.jpa.entity.OutboundOrderEntity;

/**
 * A17 は集計を含むので docs/05 の Q17a・Q17b と同じ文をネイティブクエリで発行する（docs/06）。
 * 違いはパラメーターの書き方だけ: Hibernate の名前付きパラメーターは {@code :name::bigint} と書けないので
 * {@code CAST(:name AS bigint)} にしている（意味は同じ）。
 */
public interface OutboundOrderRepository extends JpaRepository<OutboundOrderEntity, Long> {

    @Query(nativeQuery = true, value = """
            SELECT count(*) FROM outbound_orders
            WHERE warehouse_id = :warehouseId
              AND requested_ship_date BETWEEN :dateFrom AND :dateTo
              AND (CAST(:ownerId AS bigint) IS NULL OR owner_id = :ownerId)
              AND (CAST(:status AS text) IS NULL OR status = :status)
              AND (CAST(:orderNo AS text) IS NULL OR order_no LIKE :orderNo || '%')""")
    long countOrders(@Param("warehouseId") long warehouseId, @Param("dateFrom") LocalDate dateFrom,
            @Param("dateTo") LocalDate dateTo, @Param("ownerId") Long ownerId, @Param("status") String status,
            @Param("orderNo") String orderNo);

    /**
     * 列は outbound_order_id, warehouse_id, owner_id, order_no, requested_ship_date, priority, ship_to_name, status,
     * line_count, total_ordered_qty, created_at。
     */
    @Query(nativeQuery = true, value = """
            SELECT o.outbound_order_id, o.warehouse_id, o.owner_id, o.order_no, o.requested_ship_date,
                   o.priority, o.ship_to_name, o.status,
                   s.line_count, s.total_ordered_qty, o.created_at
            FROM outbound_orders o
            JOIN LATERAL (
              SELECT count(*) AS line_count, sum(ol.ordered_qty) AS total_ordered_qty
              FROM outbound_order_lines ol WHERE ol.outbound_order_id = o.outbound_order_id
            ) s ON true
            WHERE o.warehouse_id = :warehouseId
              AND o.requested_ship_date BETWEEN :dateFrom AND :dateTo
              AND (CAST(:ownerId AS bigint) IS NULL OR o.owner_id = :ownerId)
              AND (CAST(:status AS text) IS NULL OR o.status = :status)
              AND (CAST(:orderNo AS text) IS NULL OR o.order_no LIKE :orderNo || '%')
            ORDER BY o.requested_ship_date, o.priority, o.outbound_order_id
            LIMIT :limit OFFSET :offset""")
    List<Object[]> searchOrders(@Param("warehouseId") long warehouseId, @Param("dateFrom") LocalDate dateFrom,
            @Param("dateTo") LocalDate dateTo, @Param("ownerId") Long ownerId, @Param("status") String status,
            @Param("orderNo") String orderNo, @Param("limit") long limit, @Param("offset") long offset);
}
