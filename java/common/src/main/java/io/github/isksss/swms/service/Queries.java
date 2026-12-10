package io.github.isksss.swms.service;

import java.time.Instant;
import java.time.LocalDate;
import java.util.List;

import io.github.isksss.swms.model.InboundPlan;
import io.github.isksss.swms.model.InboundPlanLine;
import io.github.isksss.swms.model.Inventory;
import io.github.isksss.swms.model.InventorySummary;
import io.github.isksss.swms.model.Item;
import io.github.isksss.swms.model.OutboundOrder;
import io.github.isksss.swms.model.OutboundOrderLine;
import io.github.isksss.swms.model.OutboundOrderSummary;
import io.github.isksss.swms.model.Transaction;
import io.github.isksss.swms.service.Rows.*;

/**
 * API が発行する問い合わせ。1メソッド = docs/05_標準SQL.md の1文（コメントの番号）。
 * SQL共通版（J-JDBC）はこのとおりに1文ずつ発行する。ORM版（J-JPA）は同じ結果を返せばよい。
 *
 * <p>該当行が無いときは null（または false・空のリスト）を返し、例外にはしない。
 * DB のエラーは例外のまま投げる（SQLSTATE は {@link DbErrors} が原因をたどって判定する）。
 */
public interface Queries {

    // ---- 参照系

    UserAuth findUser(String loginId); // Q01a

    List<Long> userWarehouses(long userId); // Q01b

    void ping(); // Q02

    Item getItem(long itemId); // Q04

    long countItems(ItemFilter f); // Q05a

    List<Item> searchItems(ItemFilter f, long limit, long offset); // Q05b

    long countInventories(InventoryFilter f); // Q08a

    List<Inventory> searchInventories(InventoryFilter f, long limit, long offset); // Q08b

    long countSummary(long warehouseId, long ownerId); // Q09a

    List<InventorySummary> searchSummary(long warehouseId, long ownerId, long limit, long offset); // Q09b

    boolean itemExists(long itemId); // Q07b・Q10a

    long countTransactions(TxnFilter f); // Q10b

    List<Transaction> searchTransactions(TxnFilter f, long limit, long offset); // Q10c

    /** Q16a。lines は空のリスト。 */
    OutboundOrder getOrder(long orderId);

    /** Q16b。allocations は空のリスト。 */
    List<OutboundOrderLine> orderLines(long orderId);

    List<AllocationView> orderAllocations(long orderId); // Q16c

    long countOrders(OrderFilter f); // Q17a

    List<OutboundOrderSummary> searchOrders(OrderFilter f, long limit, long offset); // Q17b

    // ---- 商品

    boolean ownerExists(long ownerId); // Q06a・R02

    Item insertItem(ItemInsert in); // Q06b

    /** Q07a。version が一致しなければ null。 */
    Item updateItem(ItemUpdate in);

    // ---- 参照チェック

    boolean warehouseExists(long warehouseId); // R01

    List<ItemRef> itemsForRef(long[] itemIds); // R03

    // ---- 入荷

    long insertInboundPlan(InboundPlanInsert in); // Q11a

    void insertInboundPlanLines(long planId, List<InboundLineInsert> lines); // Q11b

    /** Q11c。lines は空のリスト。 */
    InboundPlan getInboundPlan(long planId);

    List<InboundPlanLine> inboundPlanLines(long planId); // Q11d

    PlanLock lockInboundPlan(long planId); // Q12a

    List<PlanLine> inboundPlanLinesRaw(long planId); // Q12b

    List<LocationRow> locationsByCodes(long warehouseId, String[] codes); // Q12c

    long receiveInventory(InventoryReceive in); // Q12d

    void insertReceiveTxn(Txn t); // Q12e

    void addReceivedQty(long lineId, long qty); // Q12f

    void updateInboundPlanStatus(long planId, String status, Instant now); // Q12g

    // ---- 移動

    InventoryKey getInventory(long inventoryId); // Q13a

    LocationRow findLocation(long warehouseId, String code); // Q13b

    CreatedId createInventoryIfAbsent(InventoryKey k, Instant now); // Q13c

    long findInventoryByKey(InventoryKey k); // Q13d

    List<InventoryQty> lockInventoryPair(long id1, long id2); // Q13e

    void addOnHand(long inventoryId, long delta, Instant now); // Q13f

    void insertMoveTxns(Txn out, Txn in); // Q13g

    List<Inventory> inventoryPairView(long id1, long id2); // Q13h

    // ---- 出荷

    long insertOrder(OrderInsert in); // Q14a

    void insertOrderLines(long orderId, List<OrderLineInsert> lines); // Q14b

    List<Long> existingWarehouses(long[] ids); // Q15a

    List<Long> existingOwners(long[] ids); // Q15b

    List<OwnerOrderNo> existingOrderNos(long[] ownerIds, String[] orderNos); // Q15c

    OrderLock lockOrderForAllocate(long orderId); // Q18a

    List<Candidate> lockCandidates(long warehouseId, long ownerId, long[] itemIds, LocalDate shipDate); // Q18b

    void addAllocated(long inventoryId, long qty, Instant now); // Q18c

    void insertAllocations(long[] lineIds, long[] inventoryIds, long[] qtys, Instant now); // Q18d

    void setLineAllocated(long lineId); // Q18e

    void markAllocated(long orderId, Instant now); // Q18f

    OrderLock lockOrderForShip(long orderId); // Q19a

    List<AllocationRow> orderAllocationsForUpdate(long orderId); // Q19b

    List<InventoryKey> lockInventoriesForShip(long[] ids); // Q19c

    void shipInventory(long inventoryId, long qty, Instant now); // Q19d

    void insertShipTxn(Txn t); // Q19e

    void setShippedQty(long orderId); // Q19f

    void markShipped(long orderId, Instant now); // Q19g

    OrderLock lockOrderForCancel(long orderId); // Q20a

    void lockInventoryIds(long[] ids); // Q20b

    void subAllocated(long inventoryId, long qty, Instant now); // Q20c

    void deleteAllocations(long orderId); // Q20d

    void resetLineAllocated(long orderId); // Q20e

    void markCancelled(long orderId, Instant now); // Q20f
}
