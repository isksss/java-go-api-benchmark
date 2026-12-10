package io.github.isksss.swms.model;

import java.util.List;

/** A15 出荷指示一括登録のレスポンス。 */
public record BulkResponse(long createdCount, List<Created> orders) {

    public record Created(long outboundOrderId, String orderNo) {
    }
}
