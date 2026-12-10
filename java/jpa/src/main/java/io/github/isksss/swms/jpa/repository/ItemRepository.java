package io.github.isksss.swms.jpa.repository;

import java.math.BigDecimal;
import java.time.Instant;

import org.springframework.data.jpa.repository.JpaRepository;
import org.springframework.data.jpa.repository.Modifying;
import org.springframework.data.jpa.repository.Query;
import org.springframework.data.repository.query.Param;

import io.github.isksss.swms.jpa.entity.ItemEntity;

public interface ItemRepository extends JpaRepository<ItemEntity, Long> {

    /** 版が一致するときだけ更新する（A07 の楽観ロック）。更新した行数を返す。 */
    @Modifying(flushAutomatically = true, clearAutomatically = true)
    @Query("""
            update Item i
            set i.itemName = :itemName, i.janCode = :janCode, i.categoryCode = :categoryCode,
                i.unitPrice = :unitPrice, i.weightG = :weightG, i.status = :status,
                i.version = i.version + 1, i.updatedAt = :now
            where i.itemId = :itemId and i.version = :version""")
    int updateIfVersion(@Param("itemId") long itemId, @Param("version") int version,
            @Param("itemName") String itemName, @Param("janCode") String janCode,
            @Param("categoryCode") String categoryCode, @Param("unitPrice") BigDecimal unitPrice,
            @Param("weightG") int weightG, @Param("status") String status, @Param("now") Instant now);
}
