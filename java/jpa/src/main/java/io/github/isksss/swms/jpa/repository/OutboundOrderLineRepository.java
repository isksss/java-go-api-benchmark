package io.github.isksss.swms.jpa.repository;

import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Modifying;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;

import io.github.isksss.swms.jpa.entity.OutboundOrderLineEntity;

/**
 * 出荷指示明細の一括更新（JPQL の UPDATE）。永続化コンテキストを通らないので、呼ぶ側は
 * 対象の明細をエンティティとして読み込んでいない状態で使う（読み込んでいると古い値が残る）。
 * 先に保留中の変更（在庫の更新など）を書き出してから実行する。
 */
public interface OutboundOrderLineRepository extends JpaRepository<OutboundOrderLineEntity, Long> {

    @Modifying(flushAutomatically = true)
    @Query("update OutboundOrderLine l set l.shippedQty = l.allocatedQty where l.outboundOrderId = :orderId")
    int setShippedQty(@Param("orderId") long orderId);

    @Modifying(flushAutomatically = true)
    @Query("update OutboundOrderLine l set l.allocatedQty = 0 where l.outboundOrderId = :orderId")
    int resetAllocatedQty(@Param("orderId") long orderId);
}
