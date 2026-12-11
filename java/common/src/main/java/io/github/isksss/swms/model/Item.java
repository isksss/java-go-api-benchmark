package io.github.isksss.swms.model;

import java.time.Instant;

/** 商品（docs/04_API詳細仕様.md の Item）。コンポーネントの順番が JSON のキーの順番になる。 */
public record Item(
        long itemId,
        long ownerId,
        String skuCode,
        String itemName,
        String janCode,
        String categoryCode,
        String unitPrice,
        long weightG,
        boolean lotManaged,
        boolean expiryManaged,
        String status,
        long version,
        Instant createdAt,
        Instant updatedAt) {
}
