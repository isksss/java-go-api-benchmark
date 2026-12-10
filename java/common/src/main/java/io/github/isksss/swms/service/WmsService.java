package io.github.isksss.swms.service;

import java.time.Instant;
import java.time.LocalDate;
import java.time.ZoneOffset;
import java.util.ArrayList;
import java.util.Comparator;
import java.util.HashMap;
import java.util.HashSet;
import java.util.LinkedHashSet;
import java.util.List;
import java.util.Map;
import java.util.Set;
import java.util.TreeMap;
import java.util.function.Function;

import io.github.isksss.swms.auth.AuthUser;
import io.github.isksss.swms.auth.JwtIssuer;
import io.github.isksss.swms.auth.Passwords;
import io.github.isksss.swms.error.AppException;
import io.github.isksss.swms.error.Detail;
import io.github.isksss.swms.model.Allocation;
import io.github.isksss.swms.model.BulkResponse;
import io.github.isksss.swms.model.InboundPlan;
import io.github.isksss.swms.model.InboundPlanLine;
import io.github.isksss.swms.model.Inventory;
import io.github.isksss.swms.model.InventorySummary;
import io.github.isksss.swms.model.Item;
import io.github.isksss.swms.model.LoginResponse;
import io.github.isksss.swms.model.MoveResponse;
import io.github.isksss.swms.model.OutboundOrder;
import io.github.isksss.swms.model.OutboundOrderLine;
import io.github.isksss.swms.model.OutboundOrderSummary;
import io.github.isksss.swms.model.Page;
import io.github.isksss.swms.model.Transaction;
import io.github.isksss.swms.service.Rows.*;

/**
 * 業務ロジックとトランザクションの境界（docs/04_API詳細仕様.md の「処理」）。
 * 発行する問い合わせの順番と回数は docs/05_標準SQL.md のとおり。
 */
public final class WmsService {

    private static final int MAX_ATTEMPTS = 3;
    private static final ZoneOffset JST = ZoneOffset.ofHours(9);

    private final Store store;
    private final JwtIssuer jwt;
    private final Passwords passwords;

    public WmsService(Store store, JwtIssuer jwt, Passwords passwords) {
        this.store = store;
        this.jwt = jwt;
        this.passwords = passwords;
    }

    // ---------------------------------------------------------------
    // トランザクション
    // ---------------------------------------------------------------

    /** 自動コミットで fn を実行する。 */
    private <T> T read(Function<Queries, T> fn) {
        try {
            return store.read(fn);
        } catch (RuntimeException e) {
            throw DbErrors.toAppException(e);
        }
    }

    /** 1トランザクションで fn を実行する。デッドロックなどは合計3回まで最初からやり直す（待ち時間なし）。 */
    private <T> T tx(Function<Queries, T> fn) {
        for (int attempt = 1; ; attempt++) {
            try {
                return store.tx(fn);
            } catch (RuntimeException e) {
                if (!DbErrors.retryable(e)) {
                    throw DbErrors.toAppException(e);
                }
                if (attempt >= MAX_ATTEMPTS) {
                    throw AppException.serviceUnavailable(e);
                }
            }
        }
    }

    private static void checkWarehouse(AuthUser p, long warehouseId) {
        if (!p.canAccessWarehouse(warehouseId)) {
            throw AppException.forbidden();
        }
    }

    private static <T> Page<T> page(List<T> items, Paging pg, long total) {
        return new Page<>(items == null ? List.of() : items, pg.page(), pg.size(), total);
    }

    private interface Counter {
        long count(Queries q);
    }

    private interface Searcher<T> {
        List<T> search(Queries q, long limit, long offset);
    }

    /** 件数を数えてから明細を取得する（件数が0、または範囲外のページなら明細の取得を省略する）。 */
    private static <T> Page<T> paged(Queries q, Paging pg, Counter counter, Searcher<T> searcher) {
        long total = counter.count(q);
        if (pg.skip(total)) {
            return page(null, pg, total);
        }
        return page(searcher.search(q, pg.size(), pg.offset()), pg, total);
    }

    private static long[] unique(long[] v) {
        LinkedHashSet<Long> seen = new LinkedHashSet<>();
        for (long x : v) {
            seen.add(x);
        }
        long[] out = new long[seen.size()];
        int i = 0;
        for (long x : seen) {
            out[i++] = x;
        }
        return out;
    }

    private static String[] unique(String[] v) {
        return new LinkedHashSet<>(List.of(v)).toArray(String[]::new);
    }

    private static int compareNullsFirst(LocalDate a, LocalDate b) {
        if (a == null && b == null) {
            return 0;
        }
        if (a == null) {
            return -1;
        }
        if (b == null) {
            return 1;
        }
        return a.compareTo(b);
    }

    private static int compareNullsLast(LocalDate a, LocalDate b) {
        if (a == null && b == null) {
            return 0;
        }
        if (a == null) {
            return 1;
        }
        if (b == null) {
            return -1;
        }
        return a.compareTo(b);
    }

    private static Detail detail(String field, String reason) {
        return new Detail(field, reason);
    }

    // ---------------------------------------------------------------
    // A01 ログイン・A03 DBヘルスチェック
    // ---------------------------------------------------------------

    private record LoginRows(UserAuth user, List<Long> whs) {
    }

    public LoginResponse login(String loginId, String password, Instant now) {
        LoginRows rows = read(q -> {
            UserAuth user = q.findUser(loginId);
            if (user == null || !user.isActive()) {
                return new LoginRows(user, null);
            }
            return new LoginRows(user, q.userWarehouses(user.userId()));
        });
        UserAuth user = rows.user();
        if (user == null || !user.isActive() || !passwords.check(user.passwordHash(), password)) {
            throw AppException.unauthorized();
        }
        String token = jwt.issue(user.userId(), user.role(), rows.whs(), now.getEpochSecond());
        return new LoginResponse(token, "Bearer", JwtIssuer.EXPIRES_IN);
    }

    public void pingDb() {
        read(q -> {
            q.ping();
            return null;
        });
    }

    // ---------------------------------------------------------------
    // 商品（A04〜A07）
    // ---------------------------------------------------------------

    public Item getItem(long itemId) {
        Item item = read(q -> q.getItem(itemId));
        if (item == null) {
            throw AppException.notFound();
        }
        return item;
    }

    public Page<Item> searchItems(ItemFilter f, Paging pg) {
        return read(q -> paged(q, pg, x -> x.countItems(f), (x, l, o) -> x.searchItems(f, l, o)));
    }

    public Item createItem(ItemInsert in) {
        return read(q -> {
            if (!q.ownerExists(in.ownerId())) {
                throw AppException.invalidReference(AppException.one("ownerId", "INVALID_REFERENCE"));
            }
            try {
                return q.insertItem(in);
            } catch (RuntimeException e) {
                if (DbErrors.isUniqueViolation(e)) {
                    throw AppException.duplicate(AppException.one("skuCode", "DUPLICATE_VALUE"));
                }
                throw e;
            }
        });
    }

    public Item updateItem(ItemUpdate in) {
        return read(q -> {
            Item item = q.updateItem(in);
            if (item != null) {
                return item;
            }
            if (!q.itemExists(in.itemId())) {
                throw AppException.notFound();
            }
            throw AppException.versionConflict();
        });
    }

    // ---------------------------------------------------------------
    // 在庫（A08〜A10）
    // ---------------------------------------------------------------

    public Page<Inventory> searchInventories(AuthUser p, InventoryFilter f, Paging pg) {
        checkWarehouse(p, f.warehouseId());
        return read(q -> paged(q, pg, x -> x.countInventories(f), (x, l, o) -> x.searchInventories(f, l, o)));
    }

    public Page<InventorySummary> inventorySummary(AuthUser p, long warehouseId, long ownerId, Paging pg) {
        checkWarehouse(p, warehouseId);
        return read(q -> paged(q, pg, x -> x.countSummary(warehouseId, ownerId),
                (x, l, o) -> x.searchSummary(warehouseId, ownerId, l, o)));
    }

    /** A10 受払履歴。日付は日本時間で解釈する。itemId が null なら存在しない ID として扱う。 */
    public Page<Transaction> transactions(AuthUser p, Long itemId, long warehouseId, LocalDate from, LocalDate to,
            Paging pg) {
        checkWarehouse(p, warehouseId);
        if (itemId == null) {
            throw AppException.notFound();
        }
        TxnFilter f = new TxnFilter(itemId, warehouseId,
                from.atStartOfDay().toInstant(JST),
                to.plusDays(1).atStartOfDay().toInstant(JST));
        return read(q -> {
            if (!q.itemExists(f.itemId())) {
                throw AppException.notFound();
            }
            return paged(q, pg, x -> x.countTransactions(f), (x, l, o) -> x.searchTransactions(f, l, o));
        });
    }

    // ---------------------------------------------------------------
    // 参照チェック（R01 → R02 → R03）
    // ---------------------------------------------------------------

    private record RefResult(List<Detail> details, Map<Long, ItemRef> items) {

        /** 商品が存在し、荷主が一致し、ACTIVE か。 */
        boolean itemOk(long itemId, long ownerId) {
            ItemRef it = items.get(itemId);
            return it != null && it.ownerId() == ownerId && "ACTIVE".equals(it.status());
        }
    }

    private static RefResult checkRefs(Queries q, long warehouseId, long ownerId, long[] itemIds) {
        List<Detail> details = new ArrayList<>();
        if (!q.warehouseExists(warehouseId)) {
            details.add(detail("warehouseId", "INVALID_REFERENCE"));
        }
        if (!q.ownerExists(ownerId)) {
            details.add(detail("ownerId", "INVALID_REFERENCE"));
        }
        Map<Long, ItemRef> items = new HashMap<>();
        for (ItemRef it : q.itemsForRef(itemIds)) {
            items.put(it.itemId(), it);
        }
        return new RefResult(details, items);
    }

    // ---------------------------------------------------------------
    // 入荷（A11・A12）
    // ---------------------------------------------------------------

    public InboundPlan createInboundPlan(AuthUser p, InboundPlanCreate in) {
        InboundPlanInsert head = in.plan();
        checkWarehouse(p, head.warehouseId());
        return tx(q -> {
            long[] itemIds = new long[in.lines().size()];
            for (int i = 0; i < itemIds.length; i++) {
                itemIds[i] = in.lines().get(i).itemId();
            }
            RefResult refs = checkRefs(q, head.warehouseId(), head.ownerId(), unique(itemIds));
            // 商品の存在・荷主・状態
            List<Detail> details = new ArrayList<>(refs.details());
            for (int i = 0; i < in.lines().size(); i++) {
                if (!refs.itemOk(in.lines().get(i).itemId(), head.ownerId())) {
                    details.add(detail("lines[" + i + "].itemId", "INVALID_REFERENCE"));
                }
            }
            if (!details.isEmpty()) {
                throw AppException.invalidReference(details);
            }
            // ロット・期限の管理区分
            for (int i = 0; i < in.lines().size(); i++) {
                InboundLineInsert l = in.lines().get(i);
                ItemRef it = refs.items().get(l.itemId());
                if (it.lotManaged() != !l.lotNo().isEmpty()) {
                    details.add(detail("lines[" + i + "].lotNo", "RULE_VIOLATION"));
                }
                if (it.expiryManaged() != (l.expiryDate() != null)) {
                    details.add(detail("lines[" + i + "].expiryDate", "RULE_VIOLATION"));
                }
            }
            if (!details.isEmpty()) {
                throw AppException.ruleViolation(details);
            }

            long planId;
            try {
                planId = q.insertInboundPlan(head);
            } catch (RuntimeException e) {
                if (DbErrors.isUniqueViolation(e)) {
                    throw AppException.duplicate(AppException.one("planNo", "DUPLICATE_VALUE"));
                }
                throw e;
            }
            q.insertInboundPlanLines(planId, in.lines());
            return loadInboundPlan(q, planId);
        });
    }

    private static InboundPlan loadInboundPlan(Queries q, long planId) {
        InboundPlan plan = q.getInboundPlan(planId);
        List<InboundPlanLine> lines = q.inboundPlanLines(planId);
        return plan.withLines(lines == null ? List.of() : lines);
    }

    /** A12 入荷実績登録。planId が null なら存在しない ID として扱う。 */
    public InboundPlan receive(AuthUser p, Long planId, List<ReceiptLine> lines, Instant now) {
        if (planId == null) {
            throw AppException.notFound();
        }
        return tx(q -> {
            PlanLock head = q.lockInboundPlan(planId);
            if (head == null) {
                throw AppException.notFound();
            }
            checkWarehouse(p, head.warehouseId());
            if (!"PLANNED".equals(head.status()) && !"RECEIVING".equals(head.status())) {
                throw AppException.invalidStatus();
            }
            List<PlanLine> planLines = q.inboundPlanLinesRaw(planId);
            Map<Long, PlanLine> byLineNo = new HashMap<>();
            for (PlanLine pl : planLines) {
                byLineNo.put(pl.lineNo, pl);
            }
            String[] codes = new String[lines.size()];
            for (int i = 0; i < codes.length; i++) {
                codes[i] = lines.get(i).locationCode();
            }
            Map<String, LocationRow> locByCode = new HashMap<>();
            for (LocationRow l : q.locationsByCodes(head.warehouseId(), unique(codes))) {
                locByCode.put(l.locationCode(), l);
            }

            List<Detail> details = new ArrayList<>();
            for (int i = 0; i < lines.size(); i++) {
                ReceiptLine l = lines.get(i);
                if (byLineNo.get(l.lineNo()) == null) {
                    details.add(detail("lines[" + i + "].lineNo", "INVALID_REFERENCE"));
                }
                LocationRow loc = locByCode.get(l.locationCode());
                if (loc == null || !loc.isActive()) {
                    details.add(detail("lines[" + i + "].locationCode", "INVALID_REFERENCE"));
                }
            }
            if (!details.isEmpty()) {
                throw AppException.invalidReference(details);
            }
            for (int i = 0; i < lines.size(); i++) {
                ReceiptLine l = lines.get(i);
                PlanLine pl = byLineNo.get(l.lineNo());
                if (pl.receivedQty + l.qty() > pl.plannedQty) {
                    details.add(detail("lines[" + i + "].qty", "RULE_VIOLATION"));
                }
            }
            if (!details.isEmpty()) {
                throw AppException.ruleViolation(details);
            }

            // 在庫キー（location_id, item_id, lot_no, expiry_date）の昇順、同じなら lineNo の昇順
            List<ReceiptLine> order = new ArrayList<>(lines);
            order.sort((la, lb) -> {
                PlanLine pa = byLineNo.get(la.lineNo());
                PlanLine pb = byLineNo.get(lb.lineNo());
                int c = Long.compare(locByCode.get(la.locationCode()).locationId(),
                        locByCode.get(lb.locationCode()).locationId());
                if (c != 0) {
                    return c;
                }
                if ((c = Long.compare(pa.itemId, pb.itemId)) != 0) {
                    return c;
                }
                if ((c = compareBytes(pa.lotNo, pb.lotNo)) != 0) {
                    return c;
                }
                if ((c = compareNullsFirst(pa.expiryDate, pb.expiryDate)) != 0) {
                    return c;
                }
                return Long.compare(la.lineNo(), lb.lineNo());
            });
            for (ReceiptLine l : order) {
                PlanLine pl = byLineNo.get(l.lineNo());
                LocationRow loc = locByCode.get(l.locationCode());
                long invId = q.receiveInventory(new InventoryReceive(head.warehouseId(), loc.locationId(),
                        head.ownerId(), pl.itemId, pl.lotNo, pl.expiryDate, l.qty(), now));
                q.insertReceiveTxn(new Txn(head.warehouseId(), head.ownerId(), pl.itemId, loc.locationId(), invId,
                        pl.lotNo, pl.expiryDate, l.qty(), planId, p.userId(), now));
                q.addReceivedQty(pl.inboundPlanLineId, l.qty());
                pl.receivedQty += l.qty();
            }
            String status = "COMPLETED";
            for (PlanLine pl : planLines) {
                if (pl.receivedQty != pl.plannedQty) {
                    status = "RECEIVING";
                    break;
                }
            }
            q.updateInboundPlanStatus(planId, status, now);
            return loadInboundPlan(q, planId);
        });
    }

    /** Go の文字列比較（バイト列の比較）と同じ順番。lot_no は ASCII なので UTF-16 の比較と同じになる。 */
    private static int compareBytes(String a, String b) {
        return a.compareTo(b);
    }

    // ---------------------------------------------------------------
    // 移動（A13）
    // ---------------------------------------------------------------

    public MoveResponse move(AuthUser p, MoveRequest in, Instant now) {
        return tx(q -> {
            InventoryKey src = q.getInventory(in.inventoryId());
            if (src == null) {
                throw AppException.invalidReference(AppException.one("inventoryId", "INVALID_REFERENCE"));
            }
            checkWarehouse(p, src.warehouseId());
            LocationRow loc = q.findLocation(src.warehouseId(), in.toLocationCode());
            if (loc == null || !loc.isActive()) {
                throw AppException.invalidReference(AppException.one("toLocationCode", "INVALID_REFERENCE"));
            }
            if (loc.locationId() == src.locationId()) {
                throw AppException.ruleViolation(AppException.one("toLocationCode", "RULE_VIOLATION"));
            }

            InventoryKey dstKey = src.withLocationId(loc.locationId());
            CreatedId created = q.createInventoryIfAbsent(dstKey, now);
            long dstId = created.created() ? created.inventoryId() : q.findInventoryByKey(dstKey);

            for (InventoryQty r : q.lockInventoryPair(src.inventoryId(), dstId)) {
                if (r.inventoryId() == src.inventoryId() && r.onHandQty() - r.allocatedQty() < in.qty()) {
                    throw AppException.insufficientStock(AppException.one("qty", "INSUFFICIENT_STOCK"));
                }
            }

            // inventory_id の昇順で更新する
            if (src.inventoryId() <= dstId) {
                q.addOnHand(src.inventoryId(), -in.qty(), now);
                q.addOnHand(dstId, in.qty(), now);
            } else {
                q.addOnHand(dstId, in.qty(), now);
                q.addOnHand(src.inventoryId(), -in.qty(), now);
            }

            Txn out = new Txn(src.warehouseId(), src.ownerId(), src.itemId(), src.locationId(), src.inventoryId(),
                    src.lotNo(), src.expiryDate(), -in.qty(), null, p.userId(), now);
            Txn inTxn = new Txn(src.warehouseId(), src.ownerId(), src.itemId(), loc.locationId(), dstId,
                    src.lotNo(), src.expiryDate(), in.qty(), null, p.userId(), now);
            q.insertMoveTxns(out, inTxn);

            Inventory from = null;
            Inventory to = null;
            for (Inventory v : q.inventoryPairView(src.inventoryId(), dstId)) {
                if (v.inventoryId() == src.inventoryId()) {
                    from = v;
                } else {
                    to = v;
                }
            }
            return new MoveResponse(from, to);
        });
    }

    // ---------------------------------------------------------------
    // 出荷指示（A14〜A17）
    // ---------------------------------------------------------------

    public OutboundOrder createOrder(AuthUser p, OrderCreate in) {
        OrderInsert head = in.order();
        checkWarehouse(p, head.warehouseId());
        return tx(q -> {
            long[] itemIds = new long[in.lines().size()];
            for (int i = 0; i < itemIds.length; i++) {
                itemIds[i] = in.lines().get(i).itemId();
            }
            RefResult refs = checkRefs(q, head.warehouseId(), head.ownerId(), unique(itemIds));
            List<Detail> details = new ArrayList<>(refs.details());
            for (int i = 0; i < in.lines().size(); i++) {
                if (!refs.itemOk(in.lines().get(i).itemId(), head.ownerId())) {
                    details.add(detail("lines[" + i + "].itemId", "INVALID_REFERENCE"));
                }
            }
            if (!details.isEmpty()) {
                throw AppException.invalidReference(details);
            }
            long orderId;
            try {
                orderId = q.insertOrder(head);
            } catch (RuntimeException e) {
                if (DbErrors.isUniqueViolation(e)) {
                    throw AppException.duplicate(AppException.one("orderNo", "DUPLICATE_VALUE"));
                }
                throw e;
            }
            q.insertOrderLines(orderId, in.lines());
            return loadOrder(q, orderId);
        });
    }

    /** A15 出荷指示一括登録。全件成功か全件失敗。 */
    public BulkResponse bulkCreateOrders(AuthUser p, List<OrderCreate> orders) {
        for (OrderCreate o : orders) {
            checkWarehouse(p, o.order().warehouseId());
        }
        return tx(q -> {
            List<Long> whIds = new ArrayList<>();
            List<Long> ownerIds = new ArrayList<>();
            List<Long> itemIds = new ArrayList<>();
            for (OrderCreate o : orders) {
                whIds.add(o.order().warehouseId());
                ownerIds.add(o.order().ownerId());
                for (OrderLineInsert l : o.lines()) {
                    itemIds.add(l.itemId());
                }
            }
            Set<Long> whSet = new HashSet<>(q.existingWarehouses(unique(toArray(whIds))));
            Set<Long> ownerSet = new HashSet<>(q.existingOwners(unique(toArray(ownerIds))));
            Map<Long, ItemRef> items = new HashMap<>();
            for (ItemRef it : q.itemsForRef(unique(toArray(itemIds)))) {
                items.put(it.itemId(), it);
            }
            RefResult refs = new RefResult(List.of(), items);
            List<Detail> details = new ArrayList<>();
            for (int i = 0; i < orders.size(); i++) {
                OrderCreate o = orders.get(i);
                if (!whSet.contains(o.order().warehouseId())) {
                    details.add(detail("orders[" + i + "].warehouseId", "INVALID_REFERENCE"));
                }
                if (!ownerSet.contains(o.order().ownerId())) {
                    details.add(detail("orders[" + i + "].ownerId", "INVALID_REFERENCE"));
                }
                for (int j = 0; j < o.lines().size(); j++) {
                    if (!refs.itemOk(o.lines().get(j).itemId(), o.order().ownerId())) {
                        details.add(detail("orders[" + i + "].lines[" + j + "].itemId", "INVALID_REFERENCE"));
                    }
                }
            }
            if (!details.isEmpty()) {
                throw AppException.invalidReference(details);
            }

            long[] keyOwners = new long[orders.size()];
            String[] keyNos = new String[orders.size()];
            for (int i = 0; i < orders.size(); i++) {
                keyOwners[i] = orders.get(i).order().ownerId();
                keyNos[i] = orders.get(i).order().orderNo();
            }
            List<OwnerOrderNo> dups = q.existingOrderNos(keyOwners, keyNos);
            if (!dups.isEmpty()) {
                Set<OwnerOrderNo> dupSet = new HashSet<>(dups);
                for (int i = 0; i < orders.size(); i++) {
                    if (dupSet.contains(new OwnerOrderNo(keyOwners[i], keyNos[i]))) {
                        details.add(detail("orders[" + i + "].orderNo", "DUPLICATE_VALUE"));
                    }
                }
                throw AppException.duplicate(details);
            }

            List<BulkResponse.Created> created = new ArrayList<>(orders.size());
            for (int i = 0; i < orders.size(); i++) {
                OrderCreate o = orders.get(i);
                long id;
                try {
                    id = q.insertOrder(o.order());
                } catch (RuntimeException e) {
                    if (DbErrors.isUniqueViolation(e)) {
                        throw AppException.duplicate(AppException.one("orders[" + i + "].orderNo", "DUPLICATE_VALUE"));
                    }
                    throw e;
                }
                q.insertOrderLines(id, o.lines());
                created.add(new BulkResponse.Created(id, o.order().orderNo()));
            }
            return new BulkResponse(created.size(), created);
        });
    }

    private static long[] toArray(List<Long> v) {
        long[] out = new long[v.size()];
        for (int i = 0; i < out.length; i++) {
            out[i] = v.get(i);
        }
        return out;
    }

    /** Q16a → Q16b → Q16c でレスポンスを組み立てる。 */
    private static OutboundOrder loadOrder(Queries q, long orderId) {
        OutboundOrder head = q.getOrder(orderId);
        if (head == null) {
            throw AppException.notFound();
        }
        return loadOrderDetail(q, head);
    }

    private static OutboundOrder loadOrderDetail(Queries q, OutboundOrder head) {
        List<OutboundOrderLine> lines = q.orderLines(head.outboundOrderId());
        List<AllocationView> allocs = q.orderAllocations(head.outboundOrderId());
        Map<Long, List<Allocation>> byLine = new HashMap<>();
        for (OutboundOrderLine l : lines) {
            byLine.put(l.outboundOrderLineId(), new ArrayList<>());
        }
        for (AllocationView a : allocs) {
            List<Allocation> list = byLine.get(a.lineId());
            if (list != null) {
                list.add(a.allocation());
            }
        }
        List<OutboundOrderLine> out = new ArrayList<>(lines.size());
        for (OutboundOrderLine l : lines) {
            out.add(l.withAllocations(byLine.get(l.outboundOrderLineId())));
        }
        return head.withLines(out);
    }

    /** A16 出荷指示詳細。orderId が null なら存在しない ID として扱う。 */
    public OutboundOrder getOrder(AuthUser p, Long orderId) {
        if (orderId == null) {
            throw AppException.notFound();
        }
        return read(q -> {
            OutboundOrder head = q.getOrder(orderId);
            if (head == null) {
                throw AppException.notFound();
            }
            checkWarehouse(p, head.warehouseId());
            return loadOrderDetail(q, head);
        });
    }

    public Page<OutboundOrderSummary> searchOrders(AuthUser p, OrderFilter f, Paging pg) {
        checkWarehouse(p, f.warehouseId());
        return read(q -> paged(q, pg, x -> x.countOrders(f), (x, l, o) -> x.searchOrders(f, l, o)));
    }

    // ---------------------------------------------------------------
    // 引当・出荷確定・取消（A18〜A20）
    // ---------------------------------------------------------------

    private record PlannedAllocation(long lineId, long inventoryId, long qty) {
    }

    private static final Comparator<Candidate> FEFO = (ca, cb) -> {
        int c = compareNullsLast(ca.expiryDate(), cb.expiryDate());
        if (c != 0) {
            return c;
        }
        if (!ca.locationType().equals(cb.locationType())) {
            return "PICK".equals(ca.locationType()) ? -1 : 1;
        }
        if ((c = ca.locationCode().compareTo(cb.locationCode())) != 0) {
            return c;
        }
        return Long.compare(ca.inventoryId(), cb.inventoryId());
    };

    /** A18 引当（FEFO・全量引当）。 */
    public OutboundOrder allocate(AuthUser p, Long orderId, Instant now) {
        if (orderId == null) {
            throw AppException.notFound();
        }
        return tx(q -> {
            OrderLock head = q.lockOrderForAllocate(orderId);
            if (head == null) {
                throw AppException.notFound();
            }
            checkWarehouse(p, head.warehouseId());
            if (!"RECEIVED".equals(head.status())) {
                throw AppException.invalidStatus();
            }
            List<OutboundOrderLine> lines = q.orderLines(orderId);
            long[] itemIds = new long[lines.size()];
            for (int i = 0; i < itemIds.length; i++) {
                itemIds[i] = lines.get(i).itemId();
            }
            List<Candidate> cands = new ArrayList<>(
                    q.lockCandidates(head.warehouseId(), head.ownerId(), unique(itemIds), head.requestedShipDate()));
            cands.sort(FEFO);
            Map<Long, List<Candidate>> byItem = new HashMap<>();
            Map<Long, Long> remaining = new HashMap<>();
            for (Candidate c : cands) {
                byItem.computeIfAbsent(c.itemId(), k -> new ArrayList<>()).add(c);
                remaining.put(c.inventoryId(), c.onHandQty() - c.allocatedQty());
            }

            List<PlannedAllocation> plans = new ArrayList<>();
            List<Detail> details = new ArrayList<>();
            for (int i = 0; i < lines.size(); i++) { // lines は lineNo の昇順
                OutboundOrderLine l = lines.get(i);
                long need = l.orderedQty();
                for (Candidate c : byItem.getOrDefault(l.itemId(), List.of())) {
                    if (need == 0) {
                        break;
                    }
                    long rest = remaining.get(c.inventoryId());
                    long take = Math.min(need, rest);
                    if (take <= 0) {
                        continue;
                    }
                    remaining.put(c.inventoryId(), rest - take);
                    need -= take;
                    plans.add(new PlannedAllocation(l.outboundOrderLineId(), c.inventoryId(), take));
                }
                if (need > 0) {
                    details.add(detail("lines[" + i + "].orderedQty", "INSUFFICIENT_STOCK"));
                }
            }
            if (!details.isEmpty()) {
                throw AppException.insufficientStock(details);
            }

            TreeMap<Long, Long> perInv = new TreeMap<>(); // inventory_id の昇順
            for (PlannedAllocation pa : plans) {
                perInv.merge(pa.inventoryId(), pa.qty(), Long::sum);
            }
            for (Map.Entry<Long, Long> e : perInv.entrySet()) {
                q.addAllocated(e.getKey(), e.getValue(), now);
            }
            long[] lineIds = new long[plans.size()];
            long[] allocInv = new long[plans.size()];
            long[] qtys = new long[plans.size()];
            for (int i = 0; i < plans.size(); i++) {
                PlannedAllocation pa = plans.get(i);
                lineIds[i] = pa.lineId();
                allocInv[i] = pa.inventoryId();
                qtys[i] = pa.qty();
            }
            q.insertAllocations(lineIds, allocInv, qtys, now);
            for (OutboundOrderLine l : lines) {
                q.setLineAllocated(l.outboundOrderLineId());
            }
            q.markAllocated(orderId, now);
            return loadOrder(q, orderId);
        });
    }

    /** A19 出荷確定。 */
    public OutboundOrder ship(AuthUser p, Long orderId, Instant now) {
        if (orderId == null) {
            throw AppException.notFound();
        }
        return tx(q -> {
            OrderLock head = q.lockOrderForShip(orderId);
            if (head == null) {
                throw AppException.notFound();
            }
            checkWarehouse(p, head.warehouseId());
            if (!"ALLOCATED".equals(head.status())) {
                throw AppException.invalidStatus();
            }
            List<AllocationRow> allocs = q.orderAllocationsForUpdate(orderId); // inventory_id → allocation_id の昇順
            long[] ids = new long[allocs.size()];
            for (int i = 0; i < ids.length; i++) {
                ids[i] = allocs.get(i).inventoryId();
            }
            Map<Long, InventoryKey> invById = new HashMap<>();
            for (InventoryKey inv : q.lockInventoriesForShip(unique(ids))) {
                invById.put(inv.inventoryId(), inv);
            }
            for (AllocationRow a : allocs) {
                q.shipInventory(a.inventoryId(), a.qty(), now);
                InventoryKey inv = invById.get(a.inventoryId());
                q.insertShipTxn(new Txn(inv.warehouseId(), inv.ownerId(), inv.itemId(), inv.locationId(),
                        inv.inventoryId(), inv.lotNo(), inv.expiryDate(), -a.qty(), orderId, p.userId(), now));
            }
            q.setShippedQty(orderId);
            q.markShipped(orderId, now);
            return loadOrder(q, orderId);
        });
    }

    /** A20 出荷指示取消。 */
    public OutboundOrder cancel(AuthUser p, Long orderId, Instant now) {
        if (orderId == null) {
            throw AppException.notFound();
        }
        return tx(q -> {
            OrderLock head = q.lockOrderForCancel(orderId);
            if (head == null) {
                throw AppException.notFound();
            }
            checkWarehouse(p, head.warehouseId());
            if (!"RECEIVED".equals(head.status()) && !"ALLOCATED".equals(head.status())) {
                throw AppException.invalidStatus();
            }
            if ("ALLOCATED".equals(head.status())) {
                List<AllocationRow> allocs = q.orderAllocationsForUpdate(orderId);
                long[] ids = new long[allocs.size()];
                for (int i = 0; i < ids.length; i++) {
                    ids[i] = allocs.get(i).inventoryId();
                }
                q.lockInventoryIds(unique(ids));
                for (AllocationRow a : allocs) {
                    q.subAllocated(a.inventoryId(), a.qty(), now);
                }
                q.deleteAllocations(orderId);
                q.resetLineAllocated(orderId);
            }
            q.markCancelled(orderId, now);
            return loadOrder(q, orderId);
        });
    }
}
