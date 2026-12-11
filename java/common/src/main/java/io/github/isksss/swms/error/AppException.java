package io.github.isksss.swms.error;

import java.util.ArrayList;
import java.util.Comparator;
import java.util.List;
import java.util.Map;

/** API のエラーレスポンスになる例外（docs/03_API共通仕様.md）。 */
public final class AppException extends RuntimeException {

    private static final Map<String, String> MESSAGES = Map.ofEntries(
            Map.entry("MALFORMED_JSON", "リクエストの形式が正しくありません"),
            Map.entry("VALIDATION_ERROR", "入力値が正しくありません"),
            Map.entry("UNAUTHORIZED", "認証に失敗しました"),
            Map.entry("FORBIDDEN", "権限がありません"),
            Map.entry("NOT_FOUND", "対象が見つかりません"),
            Map.entry("METHOD_NOT_ALLOWED", "許可されていないメソッドです"),
            Map.entry("DUPLICATE", "すでに登録されています"),
            Map.entry("VERSION_CONFLICT", "他の更新と競合しました"),
            Map.entry("INVALID_STATUS", "現在の状態では実行できません"),
            Map.entry("INSUFFICIENT_STOCK", "在庫が不足しています"),
            Map.entry("LOCK_TIMEOUT", "処理が混み合っています"),
            Map.entry("PAYLOAD_TOO_LARGE", "リクエストが大きすぎます"),
            Map.entry("INVALID_REFERENCE", "参照先が見つかりません"),
            Map.entry("RULE_VIOLATION", "業務ルールに違反しています"),
            Map.entry("INTERNAL_ERROR", "システムエラーが発生しました"),
            Map.entry("SERVICE_UNAVAILABLE", "処理が混み合っています"));

    private static final Comparator<Detail> ORDER =
            Comparator.comparing(Detail::field).thenComparing(Detail::reason);

    private final int status;
    private final String code;
    private final List<Detail> details;

    private AppException(int status, String code, List<Detail> details) {
        this(status, code, details, null);
    }

    private AppException(int status, String code, List<Detail> details, Throwable cause) {
        super(code, cause, false, false); // 業務エラーなのでスタックトレースは取らない（原因の例外は残す）
        this.status = status;
        this.code = code;
        this.details = details == null ? List.of() : details;
    }

    public int status() {
        return status;
    }

    public String code() {
        return code;
    }

    /** レスポンスボディ。details は field → reason の昇順（文字コード順）に並べる。 */
    public ErrorBody body() {
        List<Detail> d = new ArrayList<>(details);
        d.sort(ORDER);
        return new ErrorBody(code, MESSAGES.get(code), d);
    }

    /** details が1件のエラーを作るための補助。 */
    public static List<Detail> one(String field, String reason) {
        return List.of(new Detail(field, reason));
    }

    public static AppException malformedJson() {
        return new AppException(400, "MALFORMED_JSON", null);
    }

    public static AppException validation(List<Detail> d) {
        return new AppException(400, "VALIDATION_ERROR", d);
    }

    public static AppException unauthorized() {
        return new AppException(401, "UNAUTHORIZED", null);
    }

    public static AppException forbidden() {
        return new AppException(403, "FORBIDDEN", null);
    }

    public static AppException notFound() {
        return new AppException(404, "NOT_FOUND", null);
    }

    public static AppException methodNotAllowed() {
        return new AppException(405, "METHOD_NOT_ALLOWED", null);
    }

    public static AppException duplicate(List<Detail> d) {
        return new AppException(409, "DUPLICATE", d);
    }

    public static AppException versionConflict() {
        return new AppException(409, "VERSION_CONFLICT", null);
    }

    public static AppException invalidStatus() {
        return new AppException(409, "INVALID_STATUS", null);
    }

    public static AppException insufficientStock(List<Detail> d) {
        return new AppException(409, "INSUFFICIENT_STOCK", d);
    }

    public static AppException lockTimeout() {
        return new AppException(409, "LOCK_TIMEOUT", null);
    }

    public static AppException payloadTooLarge() {
        return new AppException(413, "PAYLOAD_TOO_LARGE", null);
    }

    public static AppException invalidReference(List<Detail> d) {
        return new AppException(422, "INVALID_REFERENCE", d);
    }

    public static AppException ruleViolation(List<Detail> d) {
        return new AppException(422, "RULE_VIOLATION", d);
    }

    public static AppException internal() {
        return new AppException(500, "INTERNAL_ERROR", null);
    }

    public static AppException serviceUnavailable() {
        return new AppException(503, "SERVICE_UNAVAILABLE", null);
    }

    /** 原因の例外（DB のエラーなど）を付けた 503。ERROR ログに原因のスタックトレースを出すため。 */
    public static AppException serviceUnavailable(Throwable cause) {
        return new AppException(503, "SERVICE_UNAVAILABLE", null, cause);
    }
}
