package io.github.isksss.swms.model;

import java.time.Instant;
import java.time.LocalDate;

/** 受払履歴の1行（A10）。 */
public record Transaction(
        long txnId,
        String txnType,
        long qty,
        String locationCode,
        String lotNo,
        LocalDate expiryDate,
        String refType,
        Long refId,
        long userId,
        Instant occurredAt) {
}
