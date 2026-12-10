package io.github.isksss.swms.validation;

import java.time.Instant;
import java.time.LocalDate;
import java.util.ArrayList;
import java.util.HashSet;
import java.util.List;
import java.util.Set;
import java.util.regex.Pattern;

import io.github.isksss.swms.model.Models;
import io.github.isksss.swms.model.ShipTo;
import io.github.isksss.swms.service.Rows.*;

/**
 * リクエストの形（JSON のボディ）と入力値の検証（docs/03・04）。
 * 項目はすべてラッパー型にして、「キーが無い・null」と値を区別する（Go のポインタ型の項目と同じ）。
 */
public final class Requests {

    private Requests() {
    }

    private static final Pattern SKU_CODE = Pattern.compile("[A-Z0-9-]+");
    private static final Pattern JAN_CODE = Pattern.compile("[0-9]{13}");
    private static final Pattern CATEGORY = Pattern.compile("[A-Z0-9]+");
    private static final Pattern UNIT_PRICE = Pattern.compile("(0|[1-9][0-9]{0,9})(\\.[0-9]{1,2})?");
    private static final Pattern PLAN_NO = Pattern.compile("[A-Z0-9-]+");
    private static final Pattern LOT_NO = Pattern.compile("[A-Za-z0-9-]+");
    private static final Pattern ORDER_NO = Pattern.compile("[A-Za-z0-9-]+");
    private static final Pattern POSTAL_CODE = Pattern.compile("[0-9]{7}");
    private static final Pattern PHONE = Pattern.compile("[0-9-]{10,15}");

    // ---------------------------------------------------------------
    // A01 ログイン
    // ---------------------------------------------------------------

    public record LoginRequest(String loginId, String password) {

        /** 検証済みの [loginId, password]。 */
        public String[] validate() {
            Checker c = new Checker();
            String id = c.str("loginId", loginId, true, 50, null);
            String pw = c.str("password", password, true, 72, null);
            c.throwIfAny();
            return new String[] {id, pw};
        }
    }

    // ---------------------------------------------------------------
    // A05 商品検索
    // ---------------------------------------------------------------

    public record Search<F>(F filter, Paging paging) {
    }

    public static Search<ItemFilter> itemSearch(QueryParams q) {
        Checker c = new Checker();
        long ownerId = q.longValue(c, "ownerId", true, 1, Checker.MAX_INT64);
        String keyword = escapeLike(q.str(c, "keyword", 50));
        String status = q.enumValue(c, "status", "ACTIVE", "INACTIVE");
        long[] pg = q.paging(c);
        c.throwIfAny();
        return new Search<>(new ItemFilter(ownerId, keyword, status), new Paging(pg[0], pg[1]));
    }

    // ---------------------------------------------------------------
    // A06 商品登録・A07 商品更新
    // ---------------------------------------------------------------

    public record ItemCreateRequest(Long ownerId, String skuCode, String itemName, String janCode,
            String categoryCode, String unitPrice, Long weightG, Boolean lotManaged, Boolean expiryManaged) {

        public ItemInsert validate(Instant now) {
            Checker c = new Checker();
            long owner = c.longValue("ownerId", ownerId, true, 1, Checker.MAX_INT64);
            String sku = c.str("skuCode", skuCode, true, 30, SKU_CODE);
            String name = c.str("itemName", itemName, true, 200, null);
            String jan = c.str("janCode", janCode, false, 0, JAN_CODE);
            String category = c.str("categoryCode", categoryCode, true, 10, CATEGORY);
            String price = c.str("unitPrice", unitPrice, true, 0, UNIT_PRICE);
            long weight = c.longValue("weightG", weightG, true, 0, 1000000);
            boolean lot = c.bool("lotManaged", lotManaged, true);
            boolean expiry = c.bool("expiryManaged", expiryManaged, true);
            c.throwIfAny();
            return new ItemInsert(owner, sku, name, jan, category, Models.normalizeDecimal2(price), weight, lot,
                    expiry, now);
        }
    }

    public record ItemUpdateRequest(String itemName, String janCode, String categoryCode, String unitPrice,
            Long weightG, String status, Long version) {

        /** itemId は 0（パスの ID はあとで入れる）。 */
        public ItemUpdate validate(Instant now) {
            Checker c = new Checker();
            String name = c.str("itemName", itemName, true, 200, null);
            String jan = c.str("janCode", janCode, false, 0, JAN_CODE);
            String category = c.str("categoryCode", categoryCode, true, 10, CATEGORY);
            String price = c.str("unitPrice", unitPrice, true, 0, UNIT_PRICE);
            long weight = c.longValue("weightG", weightG, true, 0, 1000000);
            String st = c.enumValue("status", status, true, "ACTIVE", "INACTIVE");
            long ver = c.longValue("version", version, true, 0, Checker.MAX_INT32);
            c.throwIfAny();
            return new ItemUpdate(0, name, jan, category, Models.normalizeDecimal2(price), weight, st, ver, now);
        }
    }

    // ---------------------------------------------------------------
    // A08 在庫照会・A09 在庫サマリ・A10 受払履歴
    // ---------------------------------------------------------------

    public static Search<InventoryFilter> inventorySearch(QueryParams q) {
        Checker c = new Checker();
        long warehouseId = q.longValue(c, "warehouseId", true, 1, Checker.MAX_INT64);
        Long ownerId = q.integer(c, "ownerId", false, 1, Checker.MAX_INT64);
        Long itemId = q.integer(c, "itemId", false, 1, Checker.MAX_INT64);
        String locationCode = escapeLike(q.str(c, "locationCode", 20));
        String lotNo = q.str(c, "lotNo", 20);
        String status = q.enumValue(c, "status", "AVAILABLE", "HOLD", "DAMAGED");
        LocalDate expiryBefore = null;
        if (q.has("expiryBefore")) {
            expiryBefore = c.date("expiryBefore", q.raw("expiryBefore"), true);
        }
        boolean includeZero = false;
        if (q.has("includeZero")) {
            switch (q.raw("includeZero")) {
                case "true" -> includeZero = true;
                case "false" -> {
                }
                case "" -> c.add("includeZero", Checker.REQUIRED);
                default -> c.add("includeZero", Checker.INVALID_FORMAT);
            }
        }
        if (!q.has("ownerId") && !q.has("itemId") && !q.has("locationCode")) {
            c.add("itemId,locationCode,ownerId", Checker.REQUIRED_ONE_OF);
        }
        long[] pg = q.paging(c);
        c.throwIfAny();
        return new Search<>(new InventoryFilter(warehouseId, ownerId, itemId, locationCode, lotNo, status,
                expiryBefore, includeZero), new Paging(pg[0], pg[1]));
    }

    public record SummaryParams(long warehouseId, long ownerId, Paging paging) {
    }

    public static SummaryParams summarySearch(QueryParams q) {
        Checker c = new Checker();
        long warehouseId = q.longValue(c, "warehouseId", true, 1, Checker.MAX_INT64);
        long ownerId = q.longValue(c, "ownerId", true, 1, Checker.MAX_INT64);
        long[] pg = q.paging(c);
        c.throwIfAny();
        return new SummaryParams(warehouseId, ownerId, new Paging(pg[0], pg[1]));
    }

    public record TxnSearchParams(long warehouseId, LocalDate from, LocalDate to, Paging paging) {
    }

    public static TxnSearchParams transactionSearch(QueryParams q) {
        Checker c = new Checker();
        long warehouseId = q.longValue(c, "warehouseId", true, 1, Checker.MAX_INT64);
        LocalDate from = c.date("from", q.raw("from"), true);
        LocalDate to = c.date("to", q.raw("to"), true);
        if (from != null && to != null && !withinDays(from, to, 31)) {
            c.add("to", Checker.OUT_OF_RANGE);
        }
        long[] pg = q.paging(c);
        c.throwIfAny();
        return new TxnSearchParams(warehouseId, from, to, new Paging(pg[0], pg[1]));
    }

    /** from <= to かつ両端を含めて days 日以内か。 */
    static boolean withinDays(LocalDate from, LocalDate to, int days) {
        if (to.isBefore(from)) {
            return false;
        }
        return !from.plusDays(days - 1).isBefore(to);
    }

    // ---------------------------------------------------------------
    // A11 入荷予定登録・A12 入荷実績登録
    // ---------------------------------------------------------------

    public record InboundPlanRequest(Long warehouseId, Long ownerId, String planNo, String supplierName,
            String plannedDate, List<InboundLineInput> lines) {

        public InboundPlanCreate validate(long userId, Instant now) {
            Checker c = new Checker();
            long wh = c.longValue("warehouseId", warehouseId, true, 1, Checker.MAX_INT64);
            long owner = c.longValue("ownerId", ownerId, true, 1, Checker.MAX_INT64);
            String no = c.str("planNo", planNo, true, 20, PLAN_NO);
            String supplier = c.str("supplierName", supplierName, true, 100, null);
            LocalDate planned = c.date("plannedDate", plannedDate, true);
            List<InboundLineInsert> out = new ArrayList<>();
            if (lines == null) {
                c.add("lines", Checker.REQUIRED);
            } else {
                if (lines.isEmpty() || lines.size() > 100) {
                    c.add("lines", Checker.OUT_OF_RANGE);
                }
                Set<Long> seen = new HashSet<>();
                for (int i = 0; i < lines.size(); i++) {
                    InboundLineInput l = lines.get(i) == null ? InboundLineInput.EMPTY : lines.get(i);
                    String p = "lines[" + i + "].";
                    Long lineNo = c.integer(p + "lineNo", l.lineNo(), true, 1, 999);
                    if (lineNo != null && !seen.add(lineNo)) {
                        c.add(p + "lineNo", Checker.DUPLICATE_VALUE);
                    }
                    long item = c.longValue(p + "itemId", l.itemId(), true, 1, Checker.MAX_INT64);
                    String lot = c.str(p + "lotNo", l.lotNo(), false, 20, LOT_NO);
                    LocalDate expiry = c.date(p + "expiryDate", l.expiryDate(), false);
                    long qty = c.longValue(p + "plannedQty", l.plannedQty(), true, 1, 1000000);
                    out.add(new InboundLineInsert(lineNo == null ? 0 : lineNo, item, lot == null ? "" : lot, expiry,
                            qty));
                }
            }
            c.throwIfAny();
            return new InboundPlanCreate(new InboundPlanInsert(wh, owner, no, supplier, planned, userId, now), out);
        }
    }

    public record InboundLineInput(Long lineNo, Long itemId, String lotNo, String expiryDate, Long plannedQty) {
        static final InboundLineInput EMPTY = new InboundLineInput(null, null, null, null, null);
    }

    public record ReceiptRequest(List<ReceiptLineInput> lines) {

        public List<ReceiptLine> validate() {
            Checker c = new Checker();
            List<ReceiptLine> out = new ArrayList<>();
            if (lines == null) {
                c.add("lines", Checker.REQUIRED);
            } else {
                if (lines.isEmpty() || lines.size() > 100) {
                    c.add("lines", Checker.OUT_OF_RANGE);
                }
                Set<Long> seen = new HashSet<>();
                for (int i = 0; i < lines.size(); i++) {
                    ReceiptLineInput l = lines.get(i) == null ? ReceiptLineInput.EMPTY : lines.get(i);
                    String p = "lines[" + i + "].";
                    Long lineNo = c.integer(p + "lineNo", l.lineNo(), true, 1, 999);
                    if (lineNo != null && !seen.add(lineNo)) {
                        c.add(p + "lineNo", Checker.DUPLICATE_VALUE);
                    }
                    long qty = c.longValue(p + "qty", l.qty(), true, 1, 1000000);
                    String loc = c.str(p + "locationCode", l.locationCode(), true, 20, null);
                    out.add(new ReceiptLine(lineNo == null ? 0 : lineNo, qty, loc == null ? "" : loc));
                }
            }
            c.throwIfAny();
            return out;
        }
    }

    public record ReceiptLineInput(Long lineNo, Long qty, String locationCode) {
        static final ReceiptLineInput EMPTY = new ReceiptLineInput(null, null, null);
    }

    // ---------------------------------------------------------------
    // A13 ロケーション移動
    // ---------------------------------------------------------------

    public record MoveRequestBody(Long inventoryId, String toLocationCode, Long qty) {

        public MoveRequest validate() {
            Checker c = new Checker();
            long inv = c.longValue("inventoryId", inventoryId, true, 1, Checker.MAX_INT64);
            String to = c.str("toLocationCode", toLocationCode, true, 20, null);
            long q = c.longValue("qty", qty, true, 1, 1000000);
            c.throwIfAny();
            return new MoveRequest(inv, to, q);
        }
    }

    // ---------------------------------------------------------------
    // A14 出荷指示登録・A15 一括登録・A17 検索
    // ---------------------------------------------------------------

    public record OrderRequest(Long warehouseId, Long ownerId, String orderNo, String requestedShipDate,
            Long priority, ShipToInput shipTo, List<OrderLineInput> lines) {

        static final OrderRequest EMPTY = new OrderRequest(null, null, null, null, null, null, null);

        /** 検証して入力を返す。keyOk は orderNo と ownerId が検証を通ったか（一括登録の重複判定用）。 */
        Validated validate(Checker c, String prefix, long userId, Instant now) {
            long wh = c.longValue(prefix + "warehouseId", warehouseId, true, 1, Checker.MAX_INT64);
            long owner = c.longValue(prefix + "ownerId", ownerId, true, 1, Checker.MAX_INT64);
            String no = c.str(prefix + "orderNo", orderNo, true, 30, ORDER_NO);
            LocalDate shipDate = c.date(prefix + "requestedShipDate", requestedShipDate, true);
            long prio = 5;
            if (priority != null) {
                prio = c.longValue(prefix + "priority", priority, true, 1, 9);
            }
            ShipTo st = null;
            if (shipTo == null) {
                c.add(prefix + "shipTo", Checker.REQUIRED);
            } else {
                String p = prefix + "shipTo.";
                st = new ShipTo(
                        c.str(p + "name", shipTo.name(), true, 100, null),
                        c.str(p + "postalCode", shipTo.postalCode(), true, 0, POSTAL_CODE),
                        c.str(p + "prefecture", shipTo.prefecture(), true, 10, null),
                        c.str(p + "address", shipTo.address(), true, 200, null),
                        c.str(p + "phone", shipTo.phone(), true, 0, PHONE));
            }
            List<OrderLineInsert> out = new ArrayList<>();
            if (lines == null) {
                c.add(prefix + "lines", Checker.REQUIRED);
            } else {
                if (lines.isEmpty() || lines.size() > 50) {
                    c.add(prefix + "lines", Checker.OUT_OF_RANGE);
                }
                Set<Long> seenLine = new HashSet<>();
                Set<Long> seenItem = new HashSet<>();
                for (int i = 0; i < lines.size(); i++) {
                    OrderLineInput l = lines.get(i) == null ? OrderLineInput.EMPTY : lines.get(i);
                    String p = prefix + "lines[" + i + "].";
                    Long lineNo = c.integer(p + "lineNo", l.lineNo(), true, 1, 999);
                    if (lineNo != null && !seenLine.add(lineNo)) {
                        c.add(p + "lineNo", Checker.DUPLICATE_VALUE);
                    }
                    Long item = c.integer(p + "itemId", l.itemId(), true, 1, Checker.MAX_INT64);
                    if (item != null && !seenItem.add(item)) {
                        c.add(p + "itemId", Checker.DUPLICATE_VALUE);
                    }
                    long qty = c.longValue(p + "orderedQty", l.orderedQty(), true, 1, 100000);
                    out.add(new OrderLineInsert(lineNo == null ? 0 : lineNo, item == null ? 0 : item, qty));
                }
            }
            OrderCreate in = new OrderCreate(new OrderInsert(wh, owner, no, shipDate, prio, st, userId, now), out);
            boolean keyOk = no != null && ownerId != null && ownerId >= 1;
            return new Validated(in, keyOk);
        }

        public OrderCreate validate(long userId, Instant now) {
            Checker c = new Checker();
            Validated v = validate(c, "", userId, now);
            c.throwIfAny();
            return v.order();
        }
    }

    record Validated(OrderCreate order, boolean keyOk) {
    }

    public record ShipToInput(String name, String postalCode, String prefecture, String address, String phone) {
    }

    public record OrderLineInput(Long lineNo, Long itemId, Long orderedQty) {
        static final OrderLineInput EMPTY = new OrderLineInput(null, null, null);
    }

    public record BulkOrderRequest(List<OrderRequest> orders) {

        public List<OrderCreate> validate(long userId, Instant now) {
            Checker c = new Checker();
            if (orders == null) {
                c.add("orders", Checker.REQUIRED);
                c.throwIfAny();
            }
            if (orders.isEmpty() || orders.size() > 100) {
                c.add("orders", Checker.OUT_OF_RANGE);
            }
            Set<OwnerOrderNo> seen = new HashSet<>();
            List<OrderCreate> out = new ArrayList<>();
            for (int i = 0; i < orders.size(); i++) {
                String prefix = "orders[" + i + "].";
                OrderRequest o = orders.get(i) == null ? OrderRequest.EMPTY : orders.get(i);
                Validated v = o.validate(c, prefix, userId, now);
                if (v.keyOk()) {
                    OwnerOrderNo k = new OwnerOrderNo(v.order().order().ownerId(), v.order().order().orderNo());
                    if (!seen.add(k)) {
                        c.add(prefix + "orderNo", Checker.DUPLICATE_VALUE);
                    }
                }
                out.add(v.order());
            }
            c.throwIfAny();
            return out;
        }
    }

    public static Search<OrderFilter> orderSearch(QueryParams q) {
        Checker c = new Checker();
        long warehouseId = q.longValue(c, "warehouseId", true, 1, Checker.MAX_INT64);
        LocalDate from = c.date("shipDateFrom", q.raw("shipDateFrom"), true);
        LocalDate to = c.date("shipDateTo", q.raw("shipDateTo"), true);
        if (from != null && to != null && !withinDays(from, to, 7)) {
            c.add("shipDateTo", Checker.OUT_OF_RANGE);
        }
        Long ownerId = q.integer(c, "ownerId", false, 1, Checker.MAX_INT64);
        String status = q.enumValue(c, "status", "RECEIVED", "ALLOCATED", "SHIPPED", "CANCELLED");
        String orderNo = escapeLike(q.str(c, "orderNo", 30));
        long[] pg = q.paging(c);
        c.throwIfAny();
        return new Search<>(new OrderFilter(warehouseId, from, to, ownerId, status, orderNo),
                new Paging(pg[0], pg[1]));
    }

    // ---------------------------------------------------------------
    // 共通
    // ---------------------------------------------------------------

    /** LIKE の特殊文字（\ % _）をエスケープする。null は null。 */
    static String escapeLike(String s) {
        if (s == null) {
            return null;
        }
        if (s.indexOf('\\') < 0 && s.indexOf('%') < 0 && s.indexOf('_') < 0) {
            return s;
        }
        StringBuilder b = new StringBuilder(s.length() + 8);
        for (int i = 0; i < s.length(); i++) {
            char ch = s.charAt(i);
            if (ch == '\\' || ch == '%' || ch == '_') {
                b.append('\\');
            }
            b.append(ch);
        }
        return b.toString();
    }

    /** パスの ID を解釈する。数値でない・0以下なら null（存在しない扱い）。 */
    public static Long pathId(String s) {
        if (s == null || s.isEmpty()) {
            return null;
        }
        for (int i = 0; i < s.length(); i++) {
            char ch = s.charAt(i);
            if (ch < '0' || ch > '9') {
                return null;
            }
        }
        try {
            long n = Long.parseLong(s);
            return n < 1 ? null : n;
        } catch (NumberFormatException e) {
            return null;
        }
    }
}
