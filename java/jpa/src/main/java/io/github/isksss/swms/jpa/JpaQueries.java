package io.github.isksss.swms.jpa;

import java.math.BigDecimal;
import java.sql.Timestamp;
import java.time.Instant;
import java.time.LocalDate;
import java.time.OffsetDateTime;
import java.util.ArrayList;
import java.util.HashMap;
import java.util.List;
import java.util.Map;

import org.springframework.stereotype.Component;
import org.springframework.transaction.annotation.Transactional;

import io.github.isksss.swms.jpa.entity.AllocationEntity;
import io.github.isksss.swms.jpa.entity.InboundPlanEntity;
import io.github.isksss.swms.jpa.entity.InboundPlanLineEntity;
import io.github.isksss.swms.jpa.entity.InventoryEntity;
import io.github.isksss.swms.jpa.entity.InventoryTransactionEntity;
import io.github.isksss.swms.jpa.entity.ItemEntity;
import io.github.isksss.swms.jpa.entity.LocationEntity;
import io.github.isksss.swms.jpa.entity.OutboundOrderEntity;
import io.github.isksss.swms.jpa.entity.OutboundOrderLineEntity;
import io.github.isksss.swms.jpa.entity.OwnerEntity;
import io.github.isksss.swms.jpa.entity.WarehouseEntity;
import io.github.isksss.swms.jpa.repository.AllocationRepository;
import io.github.isksss.swms.jpa.repository.InventoryRepository;
import io.github.isksss.swms.jpa.repository.ItemRepository;
import io.github.isksss.swms.jpa.repository.OutboundOrderLineRepository;
import io.github.isksss.swms.jpa.repository.OutboundOrderRepository;
import io.github.isksss.swms.jpa.repository.UserRepository;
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
import jakarta.persistence.EntityManager;
import jakarta.persistence.LockModeType;
import jakarta.persistence.PersistenceContext;
import jakarta.persistence.Tuple;
import jakarta.persistence.TypedQuery;

/**
 * {@link Queries} の Spring Data JPA（Hibernate）による実装（ORM版）。SQL は Hibernate が組み立てる
 * （docs/05 と同じとは限らない）。集計の A09・A17 だけは docs/06 に従い docs/05 と同じ文をネイティブクエリで発行する。
 *
 * <ul>
 * <li>参照は {@link EntityManager}（find・JPQL）と Spring Data のリポジトリ。関連は JOIN FETCH で一緒に取る（N+1 を避ける）</li>
 * <li>行ロックは {@link LockModeType#PESSIMISTIC_WRITE}。複数行は ORDER BY 主キーの問い合わせで取り、主キーの昇順にロックする</li>
 * <li>1行の更新は、行ロックで取得済みのエンティティを書き換える（コミット時、または次の問い合わせの前に UPDATE される）</li>
 * <li>INSERT は persist。主キーが IDENTITY なので persist の時点で INSERT され、一意制約違反はその場で例外になる</li>
 * </ul>
 *
 * <p>行ロックを取る前に同じ在庫行をエンティティとして読み込まない（読み込むと、ロックを取る問い合わせが永続化コンテキストの
 * 古い値を返すため）。ロックの前に在庫行のキーだけが要る A13 は、エンティティではなく列を選んで取る。
 */
@Component
class JpaQueries implements Queries {

    private static final String AVAILABLE = "AVAILABLE";

    @PersistenceContext
    private EntityManager em;

    private final UserRepository users;
    private final ItemRepository items;
    private final InventoryRepository inventories;
    private final OutboundOrderRepository orders;
    private final OutboundOrderLineRepository orderLines;
    private final AllocationRepository allocations;

    JpaQueries(UserRepository users, ItemRepository items, InventoryRepository inventories,
            OutboundOrderRepository orders, OutboundOrderLineRepository orderLines, AllocationRepository allocations) {
        this.users = users;
        this.items = items;
        this.inventories = inventories;
        this.orders = orders;
        this.orderLines = orderLines;
        this.allocations = allocations;
    }

    // ---------------------------------------------------------------
    // 値の変換
    // ---------------------------------------------------------------

    private static <T> T first(List<T> rows) {
        return rows.isEmpty() ? null : rows.get(0);
    }

    private static List<Long> list(long[] v) {
        List<Long> out = new ArrayList<>(v.length);
        for (long x : v) {
            out.add(x);
        }
        return out;
    }

    private static long num(Object v) {
        return v == null ? 0 : ((Number) v).longValue();
    }

    /** ネイティブクエリの date 列（Hibernate の設定によって LocalDate か java.sql.Date）。 */
    private static LocalDate date(Object v) {
        if (v == null) {
            return null;
        }
        if (v instanceof LocalDate d) {
            return d;
        }
        return ((java.sql.Date) v).toLocalDate();
    }

    /** ネイティブクエリの timestamptz 列。 */
    private static Instant instant(Object v) {
        return switch (v) {
            case null -> null;
            case Instant t -> t;
            case OffsetDateTime t -> t.toInstant();
            case Timestamp t -> t.toInstant();
            default -> throw new IllegalStateException("timestamptz の型が想定外: " + v.getClass());
        };
    }

    private LocationEntity locationRef(long locationId) {
        return em.getReference(LocationEntity.class, locationId);
    }

    private ItemEntity itemRef(long itemId) {
        return em.getReference(ItemEntity.class, itemId);
    }

    private static Item toItem(ItemEntity it) {
        return new Item(it.getItemId(), it.getOwnerId(), it.getSkuCode(), it.getItemName(), it.getJanCode(),
                it.getCategoryCode(), Models.decimal2(it.getUnitPrice()), it.getWeightG(), it.isLotManaged(),
                it.isExpiryManaged(), it.getStatus(), it.getVersion(), it.getCreatedAt(), it.getUpdatedAt());
    }

    /** location・item を JOIN FETCH した在庫行から作る。 */
    private static Inventory toInventory(InventoryEntity x) {
        return Inventory.of(x.getInventoryId(), x.getWarehouseId(), x.getLocationId(),
                x.getLocation().getLocationCode(), x.getOwnerId(), x.getItemId(), x.getItem().getSkuCode(),
                x.getItem().getItemName(), x.getLotNo(), x.getExpiryDate(), x.getStatus(), x.getOnHandQty(),
                x.getAllocatedQty(), x.getUpdatedAt());
    }

    /** 条件を足していく JPQL。 */
    private static final class Jpql {
        private final StringBuilder sb;
        private final Map<String, Object> params = new HashMap<>();

        Jpql(String head) {
            sb = new StringBuilder(head);
        }

        Jpql and(String cond) {
            sb.append(" and ").append(cond);
            return this;
        }

        Jpql and(String cond, String name, Object value) {
            if (value != null) {
                sb.append(" and ").append(cond);
                params.put(name, value);
            }
            return this;
        }

        Jpql param(String name, Object value) {
            params.put(name, value);
            return this;
        }

        Jpql append(String s) {
            sb.append(s);
            return this;
        }

        <T> TypedQuery<T> query(EntityManager em, Class<T> type) {
            TypedQuery<T> q = em.createQuery(sb.toString(), type);
            params.forEach(q::setParameter);
            return q;
        }
    }

    private static <T> List<T> page(TypedQuery<T> q, long limit, long offset) {
        return q.setFirstResult(Math.toIntExact(offset)).setMaxResults(Math.toIntExact(limit)).getResultList();
    }

    // ---------------------------------------------------------------
    // 参照系
    // ---------------------------------------------------------------

    @Override
    public UserAuth findUser(String loginId) {
        return users.findByLoginId(loginId)
                .map(u -> new UserAuth(u.getUserId(), u.getPasswordHash(), u.getRole(), u.isActive()))
                .orElse(null);
    }

    @Override
    public List<Long> userWarehouses(long userId) {
        return users.findWarehouseIds(userId);
    }

    @Override
    public void ping() {
        em.createNativeQuery("SELECT 1").getSingleResult();
    }

    @Override
    public Item getItem(long itemId) {
        ItemEntity it = em.find(ItemEntity.class, itemId);
        return it == null ? null : toItem(it);
    }

    private static Jpql itemWhere(String head, ItemFilter f) {
        Jpql q = new Jpql(head + " where i.ownerId = :ownerId").param("ownerId", f.ownerId());
        if (f.keyword() != null) {
            q.and("(i.skuCode like :prefix escape '\\' or i.itemName like :infix escape '\\')")
                    .param("prefix", f.keyword() + "%").param("infix", "%" + f.keyword() + "%");
        }
        return q.and("i.status = :status", "status", f.status());
    }

    @Override
    public long countItems(ItemFilter f) {
        return itemWhere("select count(i) from Item i", f).query(em, Long.class).getSingleResult();
    }

    @Override
    public List<Item> searchItems(ItemFilter f, long limit, long offset) {
        TypedQuery<ItemEntity> q = itemWhere("select i from Item i", f).append(" order by i.skuCode")
                .query(em, ItemEntity.class);
        return page(q, limit, offset).stream().map(JpaQueries::toItem).toList();
    }

    private static Jpql inventoryWhere(String head, InventoryFilter f) {
        return new Jpql(head + " where i.warehouseId = :warehouseId").param("warehouseId", f.warehouseId())
                .and("i.ownerId = :ownerId", "ownerId", f.ownerId())
                .and("i.itemId = :itemId", "itemId", f.itemId())
                .and("l.locationCode like :locationCode escape '\\'", "locationCode",
                        f.locationCode() == null ? null : f.locationCode() + "%")
                .and("i.lotNo = :lotNo", "lotNo", f.lotNo())
                .and("i.status = :status", "status", f.status())
                .and("i.expiryDate < :expiryBefore", "expiryBefore", f.expiryBefore())
                .append(f.includeZero() ? "" : " and i.onHandQty > 0");
    }

    @Override
    public long countInventories(InventoryFilter f) {
        return inventoryWhere("select count(i) from Inventory i join i.location l", f)
                .query(em, Long.class).getSingleResult();
    }

    @Override
    public List<Inventory> searchInventories(InventoryFilter f, long limit, long offset) {
        TypedQuery<InventoryEntity> q = inventoryWhere(
                "select i from Inventory i join fetch i.location l join fetch i.item", f)
                .append(" order by l.locationCode, i.inventoryId").query(em, InventoryEntity.class);
        return page(q, limit, offset).stream().map(JpaQueries::toInventory).toList();
    }

    @Override
    public long countSummary(long warehouseId, long ownerId) {
        return inventories.countSummary(warehouseId, ownerId);
    }

    @Override
    public List<InventorySummary> searchSummary(long warehouseId, long ownerId, long limit, long offset) {
        return inventories.searchSummary(warehouseId, ownerId, limit, offset).stream()
                .map(r -> new InventorySummary(num(r[0]), (String) r[1], (String) r[2], num(r[3]), num(r[4]),
                        num(r[5]), num(r[6]), num(r[7]), num(r[8]), date(r[9])))
                .toList();
    }

    @Override
    public boolean itemExists(long itemId) {
        return em.find(ItemEntity.class, itemId) != null;
    }

    private static Jpql txnWhere(String head, TxnFilter f) {
        return new Jpql(head + " where t.itemId = :itemId and t.warehouseId = :warehouseId"
                + " and t.occurredAt >= :from and t.occurredAt < :to")
                .param("itemId", f.itemId()).param("warehouseId", f.warehouseId())
                .param("from", f.from()).param("to", f.to());
    }

    @Override
    public long countTransactions(TxnFilter f) {
        return txnWhere("select count(t) from InventoryTransaction t", f).query(em, Long.class).getSingleResult();
    }

    @Override
    public List<Transaction> searchTransactions(TxnFilter f, long limit, long offset) {
        TypedQuery<InventoryTransactionEntity> q = txnWhere(
                "select t from InventoryTransaction t join fetch t.location", f)
                .append(" order by t.occurredAt desc, t.txnId desc").query(em, InventoryTransactionEntity.class);
        return page(q, limit, offset).stream()
                .map(x -> new Transaction(x.getTxnId(), x.getTxnType(), x.getQty(),
                        x.getLocation().getLocationCode(), Models.lotNo(x.getLotNo()), x.getExpiryDate(),
                        x.getRefType(), x.getRefId(), x.getUserId(), x.getOccurredAt()))
                .toList();
    }

    @Override
    public OutboundOrder getOrder(long orderId) {
        OutboundOrderEntity o = em.find(OutboundOrderEntity.class, orderId);
        if (o == null) {
            return null;
        }
        return new OutboundOrder(o.getOutboundOrderId(), o.getWarehouseId(), o.getOwnerId(), o.getOrderNo(),
                o.getRequestedShipDate(), o.getPriority(),
                new ShipTo(o.getShipToName(), o.getShipToPostalCode(), o.getShipToPrefecture(),
                        o.getShipToAddress(), o.getShipToPhone()),
                o.getStatus(), o.getVersion(), List.of(), o.getAllocatedAt(), o.getShippedAt(),
                o.getCancelledAt(), o.getCreatedAt(), o.getUpdatedAt());
    }

    @Override
    public List<OutboundOrderLine> orderLines(long orderId) {
        return em.createQuery("""
                select l from OutboundOrderLine l join fetch l.item
                where l.outboundOrderId = :orderId order by l.lineNo""", OutboundOrderLineEntity.class)
                .setParameter("orderId", orderId).getResultList().stream()
                .map(x -> new OutboundOrderLine(x.getOutboundOrderLineId(), x.getLineNo(), x.getItemId(),
                        x.getItem().getSkuCode(), x.getItem().getItemName(), x.getOrderedQty(),
                        x.getAllocatedQty(), x.getShippedQty(), List.of()))
                .toList();
    }

    @Override
    public List<AllocationView> orderAllocations(long orderId) {
        return em.createQuery("""
                select a from Allocation a
                join OutboundOrderLine ol on ol.outboundOrderLineId = a.outboundOrderLineId
                join fetch a.inventory i join fetch i.location
                where ol.outboundOrderId = :orderId order by a.allocationId""", AllocationEntity.class)
                .setParameter("orderId", orderId).getResultList().stream()
                .map(a -> {
                    InventoryEntity i = a.getInventory();
                    return new AllocationView(a.getOutboundOrderLineId(), new Allocation(a.getAllocationId(),
                            a.getInventoryId(), i.getLocation().getLocationCode(), Models.lotNo(i.getLotNo()),
                            i.getExpiryDate(), a.getQty()));
                })
                .toList();
    }

    @Override
    public long countOrders(OrderFilter f) {
        return orders.countOrders(f.warehouseId(), f.dateFrom(), f.dateTo(), f.ownerId(), f.status(), f.orderNo());
    }

    @Override
    public List<OutboundOrderSummary> searchOrders(OrderFilter f, long limit, long offset) {
        return orders.searchOrders(f.warehouseId(), f.dateFrom(), f.dateTo(), f.ownerId(), f.status(),
                f.orderNo(), limit, offset).stream()
                .map(r -> new OutboundOrderSummary(num(r[0]), num(r[1]), num(r[2]), (String) r[3], date(r[4]),
                        num(r[5]), (String) r[6], (String) r[7], num(r[8]), num(r[9]), instant(r[10])))
                .toList();
    }

    // ---------------------------------------------------------------
    // 商品
    // ---------------------------------------------------------------

    @Override
    public boolean ownerExists(long ownerId) {
        return em.find(OwnerEntity.class, ownerId) != null;
    }

    /** A06 はトランザクションを張らずに呼ばれるので、INSERT だけを1つのトランザクションにする（JPA の書き込みに必要）。 */
    @Override
    @Transactional
    public Item insertItem(ItemInsert in) {
        ItemEntity it = new ItemEntity(in.ownerId(), in.skuCode(), in.itemName(), in.janCode(), in.categoryCode(),
                new BigDecimal(in.unitPrice()), Math.toIntExact(in.weightG()), in.lotManaged(), in.expiryManaged(),
                "ACTIVE", 0, in.now(), in.now());
        em.persist(it);
        return toItem(it);
    }

    /** A07 も同じくトランザクションを張る。版が一致したら UPDATE し、更新後の行を読み直す。 */
    @Override
    @Transactional
    public Item updateItem(ItemUpdate in) {
        int n = items.updateIfVersion(in.itemId(), Math.toIntExact(in.version()), in.itemName(), in.janCode(),
                in.categoryCode(), new BigDecimal(in.unitPrice()), Math.toIntExact(in.weightG()), in.status(),
                in.now());
        if (n == 0) {
            return null;
        }
        return toItem(em.find(ItemEntity.class, in.itemId()));
    }

    // ---------------------------------------------------------------
    // 参照チェック
    // ---------------------------------------------------------------

    @Override
    public boolean warehouseExists(long warehouseId) {
        return em.find(WarehouseEntity.class, warehouseId) != null;
    }

    @Override
    public List<ItemRef> itemsForRef(long[] itemIds) {
        return em.createQuery("select i from Item i where i.itemId in :ids", ItemEntity.class)
                .setParameter("ids", list(itemIds)).getResultList().stream()
                .map(x -> new ItemRef(x.getItemId(), x.getOwnerId(), x.isLotManaged(), x.isExpiryManaged(),
                        x.getStatus()))
                .toList();
    }

    // ---------------------------------------------------------------
    // 入荷
    // ---------------------------------------------------------------

    @Override
    public long insertInboundPlan(InboundPlanInsert in) {
        InboundPlanEntity p = new InboundPlanEntity(in.warehouseId(), in.ownerId(), in.planNo(), in.supplierName(),
                in.plannedDate(), "PLANNED", in.createdBy(), in.now());
        em.persist(p);
        return p.getInboundPlanId();
    }

    @Override
    public void insertInboundPlanLines(long planId, List<InboundLineInsert> lines) {
        for (InboundLineInsert l : lines) {
            em.persist(new InboundPlanLineEntity(planId, Math.toIntExact(l.lineNo()), l.itemId(),
                    itemRef(l.itemId()), l.lotNo(), l.expiryDate(), Math.toIntExact(l.plannedQty())));
        }
    }

    @Override
    public InboundPlan getInboundPlan(long planId) {
        InboundPlanEntity p = em.find(InboundPlanEntity.class, planId);
        return new InboundPlan(p.getInboundPlanId(), p.getWarehouseId(), p.getOwnerId(), p.getPlanNo(),
                p.getSupplierName(), p.getPlannedDate(), p.getStatus(), p.getVersion(), List.of(),
                p.getCreatedAt(), p.getUpdatedAt());
    }

    @Override
    public List<InboundPlanLine> inboundPlanLines(long planId) {
        return em.createQuery("""
                select l from InboundPlanLine l join fetch l.item
                where l.inboundPlanId = :planId order by l.lineNo""", InboundPlanLineEntity.class)
                .setParameter("planId", planId).getResultList().stream()
                .map(x -> new InboundPlanLine(x.getInboundPlanLineId(), x.getLineNo(), x.getItemId(),
                        x.getItem().getSkuCode(), Models.lotNo(x.getLotNo()), x.getExpiryDate(), x.getPlannedQty(),
                        x.getReceivedQty()))
                .toList();
    }

    @Override
    public PlanLock lockInboundPlan(long planId) {
        InboundPlanEntity p = em.find(InboundPlanEntity.class, planId, LockModeType.PESSIMISTIC_WRITE);
        return p == null ? null : new PlanLock(p.getInboundPlanId(), p.getWarehouseId(), p.getOwnerId(), p.getStatus());
    }

    @Override
    public List<PlanLine> inboundPlanLinesRaw(long planId) {
        return em.createQuery("select l from InboundPlanLine l where l.inboundPlanId = :planId",
                InboundPlanLineEntity.class)
                .setParameter("planId", planId).getResultList().stream()
                .map(x -> new PlanLine(x.getInboundPlanLineId(), x.getLineNo(), x.getItemId(), x.getLotNo(),
                        x.getExpiryDate(), x.getPlannedQty(), x.getReceivedQty()))
                .toList();
    }

    @Override
    public List<LocationRow> locationsByCodes(long warehouseId, String[] codes) {
        return em.createQuery(
                "select l from Location l where l.warehouseId = :warehouseId and l.locationCode in :codes",
                LocationEntity.class)
                .setParameter("warehouseId", warehouseId).setParameter("codes", List.of(codes))
                .getResultList().stream()
                .map(l -> new LocationRow(l.getLocationId(), l.getLocationCode(), l.isActive()))
                .toList();
    }

    /** 在庫行の一意キー（location, owner, item, lot, expiry, status）で絞る問い合わせ。 */
    private <T> TypedQuery<T> byKey(String select, Class<T> type, long locationId, long ownerId, long itemId,
            String lotNo, LocalDate expiry, String status) {
        return new Jpql(select + " from Inventory i where i.locationId = :locationId and i.ownerId = :ownerId"
                + " and i.itemId = :itemId and i.lotNo = :lotNo and i.status = :status")
                .param("locationId", locationId).param("ownerId", ownerId).param("itemId", itemId)
                .param("lotNo", lotNo).param("status", status)
                .append(expiry == null ? " and i.expiryDate is null" : "")
                .and("i.expiryDate = :expiry", "expiry", expiry)
                .query(em, type);
    }

    /**
     * 在庫行を行ロック付きで取得し、無ければ作り（persist で INSERT）、あれば加算する（docs/06）。
     * 同時に作られて一意制約違反（uq_inventories_key）になったときは、service がトランザクションをやり直す。
     */
    @Override
    public long receiveInventory(InventoryReceive in) {
        InventoryEntity inv = first(byKey("select i", InventoryEntity.class, in.locationId(), in.ownerId(),
                in.itemId(), in.lotNo(), in.expiryDate(), AVAILABLE)
                .setLockMode(LockModeType.PESSIMISTIC_WRITE).getResultList());
        if (inv == null) {
            inv = new InventoryEntity(in.warehouseId(), in.locationId(), locationRef(in.locationId()), in.ownerId(),
                    in.itemId(), itemRef(in.itemId()), in.lotNo(), in.expiryDate(), AVAILABLE,
                    Math.toIntExact(in.qty()), in.now());
            em.persist(inv);
            return inv.getInventoryId();
        }
        inv.addQty(Math.toIntExact(in.qty()), 0, in.now());
        return inv.getInventoryId();
    }

    private static InventoryTransactionEntity newTxn(Txn t, String type, String refType, LocationEntity location) {
        return new InventoryTransactionEntity(t.warehouseId(), t.ownerId(), t.itemId(), t.locationId(), location,
                t.inventoryId(), t.lotNo(), t.expiryDate(), type, Math.toIntExact(t.qty()), refType, t.refId(),
                t.userId(), t.occurredAt());
    }

    @Override
    public void insertReceiveTxn(Txn t) {
        em.persist(newTxn(t, "RECEIVE", "INBOUND_PLAN", locationRef(t.locationId())));
    }

    @Override
    public void addReceivedQty(long lineId, long qty) {
        em.find(InboundPlanLineEntity.class, lineId).addReceivedQty(Math.toIntExact(qty));
    }

    @Override
    public void updateInboundPlanStatus(long planId, String status, Instant now) {
        em.find(InboundPlanEntity.class, planId).changeStatus(status, now);
    }

    // ---------------------------------------------------------------
    // 移動
    // ---------------------------------------------------------------

    /** 移動元のキー項目。後で行ロックを取るので、エンティティとしては読み込まない（列を選ぶ）。 */
    @Override
    public InventoryKey getInventory(long inventoryId) {
        Tuple t = first(em.createQuery("""
                select i.inventoryId, i.warehouseId, i.locationId, i.ownerId, i.itemId, i.lotNo, i.expiryDate, i.status
                from Inventory i where i.inventoryId = :id""", Tuple.class)
                .setParameter("id", inventoryId).getResultList());
        if (t == null) {
            return null;
        }
        return new InventoryKey(t.get(0, Long.class), t.get(1, Long.class), t.get(2, Long.class),
                t.get(3, Long.class), t.get(4, Long.class), t.get(5, String.class), t.get(6, LocalDate.class),
                t.get(7, String.class));
    }

    @Override
    public LocationRow findLocation(long warehouseId, String code) {
        LocationEntity l = first(em.createQuery(
                "select l from Location l where l.warehouseId = :warehouseId and l.locationCode = :code",
                LocationEntity.class)
                .setParameter("warehouseId", warehouseId).setParameter("code", code).getResultList());
        return l == null ? null : new LocationRow(l.getLocationId(), l.getLocationCode(), l.isActive());
    }

    /**
     * 移動先の在庫行を探し（ロック無し、ID だけ）、無ければ数量0で作る。戻り値は常に ID が決まった状態（created = true）。
     * 行ロックは {@link #lockInventoryPair} で主キーの昇順に取るので、ここでは取らない（Go の GORM 版と同じ）。
     * 同時に作られて一意制約違反になったときは、service がトランザクションをやり直す。
     */
    @Override
    public CreatedId createInventoryIfAbsent(InventoryKey k, Instant now) {
        Long id = first(byKey("select i.inventoryId", Long.class, k.locationId(), k.ownerId(), k.itemId(),
                k.lotNo(), k.expiryDate(), k.status()).getResultList());
        if (id != null) {
            return new CreatedId(id, true);
        }
        InventoryEntity inv = new InventoryEntity(k.warehouseId(), k.locationId(), locationRef(k.locationId()),
                k.ownerId(), k.itemId(), itemRef(k.itemId()), k.lotNo(), k.expiryDate(), k.status(), 0, now);
        em.persist(inv);
        return new CreatedId(inv.getInventoryId(), true);
    }

    @Override
    public long findInventoryByKey(InventoryKey k) {
        return byKey("select i.inventoryId", Long.class, k.locationId(), k.ownerId(), k.itemId(), k.lotNo(),
                k.expiryDate(), k.status()).getSingleResult();
    }

    /** 在庫行を ID で行ロック付きで取得する（主キーの昇順にロックする）。 */
    private List<InventoryEntity> lockInventories(List<Long> ids) {
        return em.createQuery("select i from Inventory i where i.inventoryId in :ids order by i.inventoryId",
                InventoryEntity.class)
                .setParameter("ids", ids).setLockMode(LockModeType.PESSIMISTIC_WRITE).getResultList();
    }

    @Override
    public List<InventoryQty> lockInventoryPair(long id1, long id2) {
        return lockInventories(List.of(id1, id2)).stream()
                .map(x -> new InventoryQty(x.getInventoryId(), x.getOnHandQty(), x.getAllocatedQty()))
                .toList();
    }

    @Override
    public void addOnHand(long inventoryId, long delta, Instant now) {
        em.find(InventoryEntity.class, inventoryId).addQty(Math.toIntExact(delta), 0, now);
    }

    @Override
    public void insertMoveTxns(Txn out, Txn in) {
        em.persist(newTxn(out, "MOVE_OUT", "INVENTORY_MOVE", locationRef(out.locationId())));
        em.persist(newTxn(in, "MOVE_IN", "INVENTORY_MOVE", locationRef(in.locationId())));
    }

    @Override
    public List<Inventory> inventoryPairView(long id1, long id2) {
        return em.createQuery("""
                select i from Inventory i join fetch i.location join fetch i.item
                where i.inventoryId in (:id1, :id2)""", InventoryEntity.class)
                .setParameter("id1", id1).setParameter("id2", id2).getResultList().stream()
                .map(JpaQueries::toInventory)
                .toList();
    }

    // ---------------------------------------------------------------
    // 出荷
    // ---------------------------------------------------------------

    @Override
    public long insertOrder(OrderInsert in) {
        ShipTo s = in.shipTo();
        OutboundOrderEntity o = new OutboundOrderEntity(in.warehouseId(), in.ownerId(), in.orderNo(),
                in.requestedShipDate(), (short) in.priority(), s.name(), s.postalCode(), s.prefecture(),
                s.address(), s.phone(), "RECEIVED", in.createdBy(), in.now());
        em.persist(o);
        return o.getOutboundOrderId();
    }

    @Override
    public void insertOrderLines(long orderId, List<OrderLineInsert> lines) {
        for (OrderLineInsert l : lines) {
            em.persist(new OutboundOrderLineEntity(orderId, Math.toIntExact(l.lineNo()), l.itemId(),
                    itemRef(l.itemId()), Math.toIntExact(l.orderedQty())));
        }
    }

    @Override
    public List<Long> existingWarehouses(long[] ids) {
        return em.createQuery("select w.warehouseId from Warehouse w where w.warehouseId in :ids", Long.class)
                .setParameter("ids", list(ids)).getResultList();
    }

    @Override
    public List<Long> existingOwners(long[] ids) {
        return em.createQuery("select o.ownerId from Owner o where o.ownerId in :ids", Long.class)
                .setParameter("ids", list(ids)).getResultList();
    }

    @Override
    public List<OwnerOrderNo> existingOrderNos(long[] ownerIds, String[] orderNos) {
        StringBuilder where = new StringBuilder();
        for (int i = 0; i < ownerIds.length; i++) {
            where.append(i == 0 ? "" : " or ").append("(o.ownerId = :owner").append(i)
                    .append(" and o.orderNo = :no").append(i).append(')');
        }
        TypedQuery<Tuple> q = em.createQuery("select o.ownerId, o.orderNo from OutboundOrder o where " + where,
                Tuple.class);
        for (int i = 0; i < ownerIds.length; i++) {
            q.setParameter("owner" + i, ownerIds[i]).setParameter("no" + i, orderNos[i]);
        }
        return q.getResultList().stream()
                .map(t -> new OwnerOrderNo(t.get(0, Long.class), t.get(1, String.class)))
                .toList();
    }

    private OrderLock lockOrder(long orderId) {
        OutboundOrderEntity o = em.find(OutboundOrderEntity.class, orderId, LockModeType.PESSIMISTIC_WRITE);
        return o == null ? null
                : new OrderLock(o.getOutboundOrderId(), o.getWarehouseId(), o.getOwnerId(),
                        o.getRequestedShipDate(), o.getStatus());
    }

    @Override
    public OrderLock lockOrderForAllocate(long orderId) {
        return lockOrder(orderId);
    }

    /** 引当候補の在庫行をロケーションと一緒に取り、在庫行だけを主キーの昇順に行ロックする。 */
    @Override
    public List<Candidate> lockCandidates(long warehouseId, long ownerId, long[] itemIds, LocalDate shipDate) {
        return em.createQuery("""
                select i from Inventory i join fetch i.location l
                where i.warehouseId = :warehouseId and i.ownerId = :ownerId and i.itemId in :itemIds
                  and i.status = 'AVAILABLE' and i.onHandQty > i.allocatedQty
                  and l.locationType in ('PICK', 'RESERVE') and l.active = true
                  and (i.expiryDate is null or i.expiryDate > :shipDate)
                order by i.inventoryId""", InventoryEntity.class)
                .setParameter("warehouseId", warehouseId).setParameter("ownerId", ownerId)
                .setParameter("itemIds", list(itemIds)).setParameter("shipDate", shipDate)
                .setLockMode(LockModeType.PESSIMISTIC_WRITE).getResultList().stream()
                .map(x -> new Candidate(x.getInventoryId(), x.getItemId(), x.getExpiryDate(),
                        x.getLocation().getLocationType(), x.getLocation().getLocationCode(), x.getOnHandQty(),
                        x.getAllocatedQty()))
                .toList();
    }

    @Override
    public void addAllocated(long inventoryId, long qty, Instant now) {
        em.find(InventoryEntity.class, inventoryId).addQty(0, Math.toIntExact(qty), now);
    }

    @Override
    public void insertAllocations(long[] lineIds, long[] inventoryIds, long[] qtys, Instant now) {
        for (int i = 0; i < lineIds.length; i++) {
            em.persist(new AllocationEntity(lineIds[i], inventoryIds[i],
                    em.getReference(InventoryEntity.class, inventoryIds[i]), Math.toIntExact(qtys[i]), now));
        }
    }

    @Override
    public void setLineAllocated(long lineId) {
        em.find(OutboundOrderLineEntity.class, lineId).allocateAll();
    }

    @Override
    public void markAllocated(long orderId, Instant now) {
        em.find(OutboundOrderEntity.class, orderId).markAllocated(now);
    }

    @Override
    public OrderLock lockOrderForShip(long orderId) {
        return lockOrder(orderId);
    }

    @Override
    public List<AllocationRow> orderAllocationsForUpdate(long orderId) {
        return em.createQuery("""
                select a from Allocation a
                join OutboundOrderLine ol on ol.outboundOrderLineId = a.outboundOrderLineId
                where ol.outboundOrderId = :orderId order by a.inventoryId, a.allocationId""", AllocationEntity.class)
                .setParameter("orderId", orderId).getResultList().stream()
                .map(a -> new AllocationRow(a.getAllocationId(), a.getInventoryId(), a.getQty()))
                .toList();
    }

    @Override
    public List<InventoryKey> lockInventoriesForShip(long[] ids) {
        return lockInventories(list(ids)).stream()
                .map(x -> new InventoryKey(x.getInventoryId(), x.getWarehouseId(), x.getLocationId(),
                        x.getOwnerId(), x.getItemId(), x.getLotNo(), x.getExpiryDate(), null))
                .toList();
    }

    @Override
    public void shipInventory(long inventoryId, long qty, Instant now) {
        int q = Math.toIntExact(qty);
        em.find(InventoryEntity.class, inventoryId).addQty(-q, -q, now);
    }

    @Override
    public void insertShipTxn(Txn t) {
        em.persist(newTxn(t, "SHIP", "OUTBOUND_ORDER", locationRef(t.locationId())));
    }

    /** 明細は永続化コンテキストに読み込んでいない（A19 は明細をエンティティとして取らない）ので一括 UPDATE でよい。 */
    @Override
    public void setShippedQty(long orderId) {
        orderLines.setShippedQty(orderId);
    }

    @Override
    public void markShipped(long orderId, Instant now) {
        em.find(OutboundOrderEntity.class, orderId).markShipped(now);
    }

    @Override
    public OrderLock lockOrderForCancel(long orderId) {
        return lockOrder(orderId);
    }

    @Override
    public void lockInventoryIds(long[] ids) {
        lockInventories(list(ids));
    }

    @Override
    public void subAllocated(long inventoryId, long qty, Instant now) {
        em.find(InventoryEntity.class, inventoryId).addQty(0, -Math.toIntExact(qty), now);
    }

    @Override
    public void deleteAllocations(long orderId) {
        allocations.deleteByOrderId(orderId);
    }

    /** {@link #setShippedQty} と同じく、明細は読み込んでいないので一括 UPDATE でよい。 */
    @Override
    public void resetLineAllocated(long orderId) {
        orderLines.resetAllocatedQty(orderId);
    }

    @Override
    public void markCancelled(long orderId, Instant now) {
        em.find(OutboundOrderEntity.class, orderId).markCancelled(now);
    }
}
