package io.github.isksss.swms.model;

import java.util.List;

/** 出荷指示の明細。 */
public record OutboundOrderLine(
        long outboundOrderLineId,
        long lineNo,
        long itemId,
        String skuCode,
        String itemName,
        long orderedQty,
        long allocatedQty,
        long shippedQty,
        List<Allocation> allocations) {

    public OutboundOrderLine withAllocations(List<Allocation> newAllocations) {
        return new OutboundOrderLine(outboundOrderLineId, lineNo, itemId, skuCode, itemName, orderedQty, allocatedQty,
                shippedQty, newAllocations);
    }
}
