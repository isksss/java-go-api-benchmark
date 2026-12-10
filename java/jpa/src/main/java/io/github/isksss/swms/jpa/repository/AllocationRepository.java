package io.github.isksss.swms.jpa.repository;

import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Modifying;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;

import io.github.isksss.swms.jpa.entity.AllocationEntity;

public interface AllocationRepository extends JpaRepository<AllocationEntity, Long> {

    /**
     * 出荷指示の引当を一括で削除する（JPQL の DELETE）。永続化コンテキストに読み込み済みの引当は管理下に残るが、
     * 以降は ID で引かない（レスポンスは問い合わせで組み立て直す）ので古い値は使われない。
     */
    @Modifying(flushAutomatically = true)
    @Query("""
            delete from Allocation a
            where a.outboundOrderLineId in (
              select l.outboundOrderLineId from OutboundOrderLine l where l.outboundOrderId = :orderId)""")
    int deleteByOrderId(@Param("orderId") long orderId);
}
