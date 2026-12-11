package io.github.isksss.swms.jdbc;

import static io.github.isksss.swms.jdbc.Sql.*;

import java.math.BigDecimal;
import java.sql.Connection;
import java.sql.ResultSet;
import java.sql.SQLException;
import java.sql.Types;
import java.time.Instant;
import java.time.LocalDate;
import java.time.OffsetDateTime;
import java.time.ZoneOffset;
import java.util.List;

import org.springframework.jdbc.core.RowMapper;
import org.springframework.jdbc.core.SqlParameterValue;
import org.springframework.jdbc.core.SqlTypeValue;
import org.springframework.jdbc.core.simple.JdbcClient;

import io.github.isksss.swms.model.Allocation;
import io.github.isksss.swms.model.InboundPlan;
import io.github.isksss.swms.model.InboundPlanLine;
import io.github.isksss.swms.model.Inventory;
import io.github.isksss.swms.model.InventorySummary;
import io.github.isksss.swms.model.Item;
import io.github.isksss.swms.model.Models;
import io.github.isksss.swms.model.OutboundOrder;
import io.github.isksss.swms.model.OutboundOrderLine;
import io.github.isksss.swms.model.OutboundOrderSummary;
import io.github.isksss.swms.model.ShipTo;
import io.github.isksss.swms.model.Transaction;
import io.github.isksss.swms.service.Queries;
import io.github.isksss.swms.service.Rows.*;

/**
 * {@link Queries} の JdbcClient による実装。1メソッドで docs/05_標準SQL.md の1文だけを発行する。
 *
 * <ul>
 * <li>パラメーターは位置指定（?）。NULL になりうる値は型付きの NULL（{@link SqlParameterValue}）で渡す
 * （型が分からない NULL だと Spring がパラメーターの型を DB に問い合わせるため）</li>
 * <li>配列は long[]・int[]・String[] を PgJDBC にそのまま渡す。date[] は createArrayOf で作る</li>
 * <li>日時は OffsetDateTime（UTC）で渡す</li>
 * </ul>
 */
final class JdbcQueries implements Queries {

    private final JdbcClient jdbc;

    JdbcQueries(JdbcClient jdbc) {
        this.jdbc = jdbc;
    }

    // ---------------------------------------------------------------
    // 値の変換
    // ---------------------------------------------------------------

    private static OffsetDateTime ts(Instant t) {
        return OffsetDateTime.ofInstant(t, ZoneOffset.UTC);
    }

    private static Instant instant(ResultSet rs, int col) throws SQLException {
        OffsetDateTime t = rs.getObject(col, OffsetDateTime.class);
        return t == null ? null : t.toInstant();
    }

    private static LocalDate date(ResultSet rs, int col) throws SQLException {
        return rs.getObject(col, LocalDate.class);
    }

    private static Long nullableLong(ResultSet rs, int col) throws SQLException {
        long v = rs.getLong(col);
        return rs.wasNull() ? null : v;
    }

    private static Object text(String s) {
        return s == null ? new SqlParameterValue(Types.VARCHAR, null) : s;
    }

    private static Object int8(Long v) {
        return v == null ? new SqlParameterValue(Types.BIGINT, null) : v;
    }

    private static Object date(LocalDate d) {
        return d == null ? new SqlParameterValue(Types.DATE, null) : d;
    }

    private static int[] int4s(long[] v) {
        int[] out = new int[v.length];
        for (int i = 0; i < v.length; i++) {
            out[i] = Math.toIntExact(v[i]);
        }
        return out;
    }

    /** date[] のパラメーター（NULL の要素を含む）。 */
    private static SqlTypeValue dateArray(LocalDate[] v) {
        return new SqlTypeValue() {
            @Override
            public void setTypeValue(java.sql.PreparedStatement ps, int paramIndex, int sqlType, String typeName)
                    throws SQLException {
                String[] s = new String[v.length];
                for (int i = 0; i < v.length; i++) {
                    s[i] = v[i] == null ? null : v[i].toString();
                }
                Connection con = ps.getConnection();
                ps.setArray(paramIndex, con.createArrayOf("date", s));
            }
        };
    }

    private static final RowMapper<Item> ITEM = (rs, n) -> new Item(
            rs.getLong(1), rs.getLong(2), rs.getString(3), rs.getString(4), rs.getString(5), rs.getString(6),
            Models.decimal2(rs.getBigDecimal(7)), rs.getInt(8), rs.getBoolean(9), rs.getBoolean(10),
            rs.getString(11), rs.getInt(12), instant(rs, 13), instant(rs, 14));

    private static final RowMapper<Inventory> INVENTORY = (rs, n) -> Inventory.of(
            rs.getLong(1), rs.getLong(2), rs.getLong(3), rs.getString(4), rs.getLong(5), rs.getLong(6),
            rs.getString(7), rs.getString(8), rs.getString(9), date(rs, 10), rs.getString(11),
            rs.getInt(12), rs.getInt(13), instant(rs, 14));

    private static final RowMapper<Integer> ONE = (rs, n) -> rs.getInt(1);

    private boolean exists(String sql, Object id) {
        return jdbc.sql(sql).param(id).query(ONE).optional().isPresent();
    }

    // ---------------------------------------------------------------
    // 参照系
    // ---------------------------------------------------------------

    @Override
    public UserAuth findUser(String loginId) {
        return jdbc.sql(Q01A).param(loginId)
                .query((rs, n) -> new UserAuth(rs.getLong(1), rs.getString(2), rs.getString(3), rs.getBoolean(4)))
                .optional().orElse(null);
    }

    @Override
    public List<Long> userWarehouses(long userId) {
        return jdbc.sql(Q01B).param(userId).query((rs, n) -> rs.getLong(1)).list();
    }

    @Override
    public void ping() {
        jdbc.sql(Q02).query(ONE).single();
    }

    @Override
    public Item getItem(long itemId) {
        return jdbc.sql(Q04).param(itemId).query(ITEM).optional().orElse(null);
    }

    private static Object[] itemArgs(ItemFilter f) {
        Object kw = text(f.keyword());
        Object st = text(f.status());
        return new Object[] {f.ownerId(), kw, kw, kw, st, st};
    }

    @Override
    public long countItems(ItemFilter f) {
        return jdbc.sql(Q05A).params(itemArgs(f)).query(Long.class).single();
    }

    @Override
    public List<Item> searchItems(ItemFilter f, long limit, long offset) {
        return jdbc.sql(Q05B).params(itemArgs(f)).param(limit).param(offset).query(ITEM).list();
    }

    private static Object[] inventoryArgs(InventoryFilter f) {
        Object owner = int8(f.ownerId());
        Object item = int8(f.itemId());
        Object loc = text(f.locationCode());
        Object lot = text(f.lotNo());
        Object st = text(f.status());
        Object exp = date(f.expiryBefore());
        return new Object[] {f.warehouseId(), owner, owner, item, item, loc, loc, lot, lot, st, st, exp, exp,
                f.includeZero()};
    }

    @Override
    public long countInventories(InventoryFilter f) {
        return jdbc.sql(Q08A).params(inventoryArgs(f)).query(Long.class).single();
    }

    @Override
    public List<Inventory> searchInventories(InventoryFilter f, long limit, long offset) {
        return jdbc.sql(Q08B).params(inventoryArgs(f)).param(limit).param(offset).query(INVENTORY).list();
    }

    @Override
    public long countSummary(long warehouseId, long ownerId) {
        return jdbc.sql(Q09A).params(warehouseId, ownerId).query(Long.class).single();
    }

    @Override
    public List<InventorySummary> searchSummary(long warehouseId, long ownerId, long limit, long offset) {
        return jdbc.sql(Q09B).params(warehouseId, ownerId, limit, offset)
                .query((rs, n) -> new InventorySummary(rs.getLong(1), rs.getString(2), rs.getString(3),
                        rs.getLong(4), rs.getLong(5), rs.getLong(6), rs.getLong(7), rs.getLong(8), rs.getLong(9),
                        date(rs, 10)))
                .list();
    }

    @Override
    public boolean itemExists(long itemId) {
        return exists(Q10A, itemId);
    }

    @Override
    public long countTransactions(TxnFilter f) {
        return jdbc.sql(Q10B).params(f.itemId(), f.warehouseId(), ts(f.from()), ts(f.to()))
                .query(Long.class).single();
    }

    @Override
    public List<Transaction> searchTransactions(TxnFilter f, long limit, long offset) {
        return jdbc.sql(Q10C).params(f.itemId(), f.warehouseId(), ts(f.from()), ts(f.to()), limit, offset)
                .query((rs, n) -> new Transaction(rs.getLong(1), rs.getString(2), rs.getInt(3), rs.getString(4),
                        Models.lotNo(rs.getString(5)), date(rs, 6), rs.getString(7), nullableLong(rs, 8),
                        rs.getLong(9), instant(rs, 10)))
                .list();
    }

    @Override
    public OutboundOrder getOrder(long orderId) {
        return jdbc.sql(Q16A).param(orderId)
                .query((rs, n) -> new OutboundOrder(rs.getLong(1), rs.getLong(2), rs.getLong(3), rs.getString(4),
                        date(rs, 5), rs.getShort(6),
                        new ShipTo(rs.getString(7), rs.getString(8), rs.getString(9), rs.getString(10),
                                rs.getString(11)),
                        rs.getString(12), rs.getInt(13), List.of(), instant(rs, 14), instant(rs, 15),
                        instant(rs, 16), instant(rs, 17), instant(rs, 18)))
                .optional().orElse(null);
    }

    @Override
    public List<OutboundOrderLine> orderLines(long orderId) {
        return jdbc.sql(Q16B).param(orderId)
                .query((rs, n) -> new OutboundOrderLine(rs.getLong(1), rs.getInt(2), rs.getLong(3),
                        rs.getString(4), rs.getString(5), rs.getInt(6), rs.getInt(7), rs.getInt(8), List.of()))
                .list();
    }

    @Override
    public List<AllocationView> orderAllocations(long orderId) {
        return jdbc.sql(Q16C).param(orderId)
                .query((rs, n) -> new AllocationView(rs.getLong(1), new Allocation(rs.getLong(2), rs.getLong(3),
                        rs.getString(4), Models.lotNo(rs.getString(5)), date(rs, 6), rs.getInt(7))))
                .list();
    }

    private static Object[] orderArgs(OrderFilter f) {
        Object owner = int8(f.ownerId());
        Object st = text(f.status());
        Object no = text(f.orderNo());
        return new Object[] {f.warehouseId(), f.dateFrom(), f.dateTo(), owner, owner, st, st, no, no};
    }

    @Override
    public long countOrders(OrderFilter f) {
        return jdbc.sql(Q17A).params(orderArgs(f)).query(Long.class).single();
    }

    @Override
    public List<OutboundOrderSummary> searchOrders(OrderFilter f, long limit, long offset) {
        return jdbc.sql(Q17B).params(orderArgs(f)).param(limit).param(offset)
                .query((rs, n) -> new OutboundOrderSummary(rs.getLong(1), rs.getLong(2), rs.getLong(3),
                        rs.getString(4), date(rs, 5), rs.getShort(6), rs.getString(7), rs.getString(8),
                        rs.getLong(9), rs.getLong(10), instant(rs, 11)))
                .list();
    }

    // ---------------------------------------------------------------
    // 商品
    // ---------------------------------------------------------------

    @Override
    public boolean ownerExists(long ownerId) {
        return exists(Q06A, ownerId);
    }

    @Override
    public Item insertItem(ItemInsert in) {
        OffsetDateTime now = ts(in.now());
        return jdbc.sql(Q06B)
                .params(in.ownerId(), in.skuCode(), in.itemName(), text(in.janCode()), in.categoryCode(),
                        new BigDecimal(in.unitPrice()), Math.toIntExact(in.weightG()), in.lotManaged(),
                        in.expiryManaged(), now, now)
                .query(ITEM).single();
    }

    @Override
    public Item updateItem(ItemUpdate in) {
        return jdbc.sql(Q07A)
                .params(in.itemName(), text(in.janCode()), in.categoryCode(), new BigDecimal(in.unitPrice()),
                        Math.toIntExact(in.weightG()), in.status(), ts(in.now()), in.itemId(),
                        Math.toIntExact(in.version()))
                .query(ITEM).optional().orElse(null);
    }

    // ---------------------------------------------------------------
    // 参照チェック
    // ---------------------------------------------------------------

    @Override
    public boolean warehouseExists(long warehouseId) {
        return exists(R01, warehouseId);
    }

    @Override
    public List<ItemRef> itemsForRef(long[] itemIds) {
        return jdbc.sql(R03).param(itemIds)
                .query((rs, n) -> new ItemRef(rs.getLong(1), rs.getLong(2), rs.getBoolean(3), rs.getBoolean(4),
                        rs.getString(5)))
                .list();
    }

    // ---------------------------------------------------------------
    // 入荷
    // ---------------------------------------------------------------

    @Override
    public long insertInboundPlan(InboundPlanInsert in) {
        OffsetDateTime now = ts(in.now());
        return jdbc.sql(Q11A)
                .params(in.warehouseId(), in.ownerId(), in.planNo(), in.supplierName(), in.plannedDate(),
                        in.createdBy(), now, now)
                .query(Long.class).single();
    }

    @Override
    public void insertInboundPlanLines(long planId, List<InboundLineInsert> lines) {
        int n = lines.size();
        int[] lineNos = new int[n];
        long[] itemIds = new long[n];
        String[] lotNos = new String[n];
        LocalDate[] expiry = new LocalDate[n];
        int[] qtys = new int[n];
        for (int i = 0; i < n; i++) {
            InboundLineInsert l = lines.get(i);
            lineNos[i] = Math.toIntExact(l.lineNo());
            itemIds[i] = l.itemId();
            lotNos[i] = l.lotNo();
            expiry[i] = l.expiryDate();
            qtys[i] = Math.toIntExact(l.plannedQty());
        }
        jdbc.sql(Q11B).params(planId, lineNos, itemIds, lotNos, dateArray(expiry), qtys).update();
    }

    @Override
    public InboundPlan getInboundPlan(long planId) {
        return jdbc.sql(Q11C).param(planId)
                .query((rs, n) -> new InboundPlan(rs.getLong(1), rs.getLong(2), rs.getLong(3), rs.getString(4),
                        rs.getString(5), date(rs, 6), rs.getString(7), rs.getInt(8), List.of(), instant(rs, 9),
                        instant(rs, 10)))
                .single();
    }

    @Override
    public List<InboundPlanLine> inboundPlanLines(long planId) {
        return jdbc.sql(Q11D).param(planId)
                .query((rs, n) -> new InboundPlanLine(rs.getLong(1), rs.getInt(2), rs.getLong(3), rs.getString(4),
                        Models.lotNo(rs.getString(5)), date(rs, 6), rs.getInt(7), rs.getInt(8)))
                .list();
    }

    @Override
    public PlanLock lockInboundPlan(long planId) {
        return jdbc.sql(Q12A).param(planId)
                .query((rs, n) -> new PlanLock(rs.getLong(1), rs.getLong(2), rs.getLong(3), rs.getString(4)))
                .optional().orElse(null);
    }

    @Override
    public List<PlanLine> inboundPlanLinesRaw(long planId) {
        return jdbc.sql(Q12B).param(planId)
                .query((rs, n) -> new PlanLine(rs.getLong(1), rs.getInt(2), rs.getLong(3), rs.getString(4),
                        date(rs, 5), rs.getInt(6), rs.getInt(7)))
                .list();
    }

    @Override
    public List<LocationRow> locationsByCodes(long warehouseId, String[] codes) {
        return jdbc.sql(Q12C).params(warehouseId, codes)
                .query((rs, n) -> new LocationRow(rs.getLong(1), rs.getString(2), rs.getBoolean(3)))
                .list();
    }

    @Override
    public long receiveInventory(InventoryReceive in) {
        OffsetDateTime now = ts(in.now());
        return jdbc.sql(Q12D)
                .params(in.warehouseId(), in.locationId(), in.ownerId(), in.itemId(), in.lotNo(),
                        date(in.expiryDate()), Math.toIntExact(in.qty()), now, now)
                .query(Long.class).single();
    }

    @Override
    public void insertReceiveTxn(Txn t) {
        jdbc.sql(Q12E)
                .params(t.warehouseId(), t.ownerId(), t.itemId(), t.locationId(), t.inventoryId(), t.lotNo(),
                        date(t.expiryDate()), Math.toIntExact(t.qty()), int8(t.refId()), t.userId(),
                        ts(t.occurredAt()))
                .update();
    }

    @Override
    public void addReceivedQty(long lineId, long qty) {
        jdbc.sql(Q12F).params(Math.toIntExact(qty), lineId).update();
    }

    @Override
    public void updateInboundPlanStatus(long planId, String status, Instant now) {
        jdbc.sql(Q12G).params(status, ts(now), planId).update();
    }

    // ---------------------------------------------------------------
    // 移動
    // ---------------------------------------------------------------

    @Override
    public InventoryKey getInventory(long inventoryId) {
        return jdbc.sql(Q13A).param(inventoryId)
                .query((rs, n) -> new InventoryKey(rs.getLong(1), rs.getLong(2), rs.getLong(3), rs.getLong(4),
                        rs.getLong(5), rs.getString(6), date(rs, 7), rs.getString(8)))
                .optional().orElse(null);
    }

    @Override
    public LocationRow findLocation(long warehouseId, String code) {
        return jdbc.sql(Q13B).params(warehouseId, code)
                .query((rs, n) -> new LocationRow(rs.getLong(1), code, rs.getBoolean(2)))
                .optional().orElse(null);
    }

    @Override
    public CreatedId createInventoryIfAbsent(InventoryKey k, Instant now) {
        OffsetDateTime t = ts(now);
        return jdbc.sql(Q13C)
                .params(k.warehouseId(), k.locationId(), k.ownerId(), k.itemId(), k.lotNo(), date(k.expiryDate()),
                        k.status(), t, t)
                .query(Long.class).optional()
                .map(id -> new CreatedId(id, true))
                .orElse(new CreatedId(0, false));
    }

    @Override
    public long findInventoryByKey(InventoryKey k) {
        return jdbc.sql(Q13D)
                .params(k.locationId(), k.ownerId(), k.itemId(), k.lotNo(), date(k.expiryDate()), k.status())
                .query(Long.class).single();
    }

    @Override
    public List<InventoryQty> lockInventoryPair(long id1, long id2) {
        return jdbc.sql(Q13E).params(id1, id2)
                .query((rs, n) -> new InventoryQty(rs.getLong(1), rs.getInt(2), rs.getInt(3)))
                .list();
    }

    @Override
    public void addOnHand(long inventoryId, long delta, Instant now) {
        jdbc.sql(Q13F).params(Math.toIntExact(delta), ts(now), inventoryId).update();
    }

    @Override
    public void insertMoveTxns(Txn out, Txn in) {
        OffsetDateTime t = ts(out.occurredAt());
        Object exp = date(out.expiryDate());
        jdbc.sql(Q13G)
                .params(out.warehouseId(), out.ownerId(), out.itemId(), out.locationId(), out.inventoryId(),
                        out.lotNo(), exp, Math.toIntExact(out.qty()), out.userId(), t,
                        out.warehouseId(), out.ownerId(), out.itemId(), in.locationId(), in.inventoryId(),
                        out.lotNo(), exp, Math.toIntExact(in.qty()), out.userId(), t)
                .update();
    }

    @Override
    public List<Inventory> inventoryPairView(long id1, long id2) {
        return jdbc.sql(Q13H).params(id1, id2).query(INVENTORY).list();
    }

    // ---------------------------------------------------------------
    // 出荷
    // ---------------------------------------------------------------

    @Override
    public long insertOrder(OrderInsert in) {
        OffsetDateTime now = ts(in.now());
        ShipTo s = in.shipTo();
        return jdbc.sql(Q14A)
                .params(in.warehouseId(), in.ownerId(), in.orderNo(), in.requestedShipDate(),
                        (short) in.priority(), s.name(), s.postalCode(), s.prefecture(), s.address(), s.phone(),
                        in.createdBy(), now, now)
                .query(Long.class).single();
    }

    @Override
    public void insertOrderLines(long orderId, List<OrderLineInsert> lines) {
        int n = lines.size();
        int[] lineNos = new int[n];
        long[] itemIds = new long[n];
        int[] qtys = new int[n];
        for (int i = 0; i < n; i++) {
            OrderLineInsert l = lines.get(i);
            lineNos[i] = Math.toIntExact(l.lineNo());
            itemIds[i] = l.itemId();
            qtys[i] = Math.toIntExact(l.orderedQty());
        }
        jdbc.sql(Q14B).params(orderId, lineNos, itemIds, qtys).update();
    }

    @Override
    public List<Long> existingWarehouses(long[] ids) {
        return jdbc.sql(Q15A).param(ids).query((rs, n) -> rs.getLong(1)).list();
    }

    @Override
    public List<Long> existingOwners(long[] ids) {
        return jdbc.sql(Q15B).param(ids).query((rs, n) -> rs.getLong(1)).list();
    }

    @Override
    public List<OwnerOrderNo> existingOrderNos(long[] ownerIds, String[] orderNos) {
        return jdbc.sql(Q15C).params(ownerIds, orderNos)
                .query((rs, n) -> new OwnerOrderNo(rs.getLong(1), rs.getString(2)))
                .list();
    }

    @Override
    public OrderLock lockOrderForAllocate(long orderId) {
        return jdbc.sql(Q18A).param(orderId)
                .query((rs, n) -> new OrderLock(rs.getLong(1), rs.getLong(2), rs.getLong(3), date(rs, 4),
                        rs.getString(5)))
                .optional().orElse(null);
    }

    @Override
    public List<Candidate> lockCandidates(long warehouseId, long ownerId, long[] itemIds, LocalDate shipDate) {
        return jdbc.sql(Q18B).params(warehouseId, ownerId, itemIds, shipDate)
                .query((rs, n) -> new Candidate(rs.getLong(1), rs.getLong(2), date(rs, 3), rs.getString(4),
                        rs.getString(5), rs.getInt(6), rs.getInt(7)))
                .list();
    }

    @Override
    public void addAllocated(long inventoryId, long qty, Instant now) {
        jdbc.sql(Q18C).params(Math.toIntExact(qty), ts(now), inventoryId).update();
    }

    @Override
    public void insertAllocations(long[] lineIds, long[] inventoryIds, long[] qtys, Instant now) {
        jdbc.sql(Q18D).params(ts(now), lineIds, inventoryIds, int4s(qtys)).update();
    }

    @Override
    public void setLineAllocated(long lineId) {
        jdbc.sql(Q18E).param(lineId).update();
    }

    @Override
    public void markAllocated(long orderId, Instant now) {
        OffsetDateTime t = ts(now);
        jdbc.sql(Q18F).params(t, t, orderId).update();
    }

    @Override
    public OrderLock lockOrderForShip(long orderId) {
        return jdbc.sql(Q19A).param(orderId)
                .query((rs, n) -> new OrderLock(rs.getLong(1), rs.getLong(2), rs.getLong(3), null, rs.getString(4)))
                .optional().orElse(null);
    }

    @Override
    public List<AllocationRow> orderAllocationsForUpdate(long orderId) {
        return jdbc.sql(Q19B).param(orderId)
                .query((rs, n) -> new AllocationRow(rs.getLong(1), rs.getLong(2), rs.getInt(3)))
                .list();
    }

    @Override
    public List<InventoryKey> lockInventoriesForShip(long[] ids) {
        return jdbc.sql(Q19C).param(ids)
                .query((rs, n) -> new InventoryKey(rs.getLong(1), rs.getLong(2), rs.getLong(5), rs.getLong(3),
                        rs.getLong(4), rs.getString(6), date(rs, 7), null))
                .list();
    }

    @Override
    public void shipInventory(long inventoryId, long qty, Instant now) {
        int q = Math.toIntExact(qty);
        jdbc.sql(Q19D).params(q, q, ts(now), inventoryId).update();
    }

    @Override
    public void insertShipTxn(Txn t) {
        jdbc.sql(Q19E)
                .params(t.warehouseId(), t.ownerId(), t.itemId(), t.locationId(), t.inventoryId(), t.lotNo(),
                        date(t.expiryDate()), Math.toIntExact(t.qty()), int8(t.refId()), t.userId(),
                        ts(t.occurredAt()))
                .update();
    }

    @Override
    public void setShippedQty(long orderId) {
        jdbc.sql(Q19F).param(orderId).update();
    }

    @Override
    public void markShipped(long orderId, Instant now) {
        OffsetDateTime t = ts(now);
        jdbc.sql(Q19G).params(t, t, orderId).update();
    }

    @Override
    public OrderLock lockOrderForCancel(long orderId) {
        return jdbc.sql(Q20A).param(orderId)
                .query((rs, n) -> new OrderLock(rs.getLong(1), rs.getLong(2), 0, null, rs.getString(3)))
                .optional().orElse(null);
    }

    @Override
    public void lockInventoryIds(long[] ids) {
        jdbc.sql(Q20B).param(ids).query((rs, n) -> rs.getLong(1)).list();
    }

    @Override
    public void subAllocated(long inventoryId, long qty, Instant now) {
        jdbc.sql(Q20C).params(Math.toIntExact(qty), ts(now), inventoryId).update();
    }

    @Override
    public void deleteAllocations(long orderId) {
        jdbc.sql(Q20D).param(orderId).update();
    }

    @Override
    public void resetLineAllocated(long orderId) {
        jdbc.sql(Q20E).param(orderId).update();
    }

    @Override
    public void markCancelled(long orderId, Instant now) {
        OffsetDateTime t = ts(now);
        jdbc.sql(Q20F).params(t, t, orderId).update();
    }
}
