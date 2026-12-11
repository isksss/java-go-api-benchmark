package io.github.isksss.swms.web;

import java.io.IOException;
import java.io.InputStream;
import java.io.UncheckedIOException;
import java.time.Instant;
import java.time.temporal.ChronoUnit;

import org.springframework.http.HttpStatus;
import org.springframework.http.MediaType;
import org.springframework.http.ResponseEntity;
import org.springframework.security.core.Authentication;
import org.springframework.security.core.context.SecurityContextHolder;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.PostMapping;
import org.springframework.web.bind.annotation.PutMapping;
import org.springframework.web.bind.annotation.RestController;

import io.github.isksss.swms.auth.AuthUser;
import io.github.isksss.swms.error.AppException;
import io.github.isksss.swms.model.Health;
import io.github.isksss.swms.service.Rows.ItemUpdate;
import io.github.isksss.swms.service.WmsService;
import io.github.isksss.swms.validation.JsonBody;
import io.github.isksss.swms.validation.QueryParams;
import io.github.isksss.swms.validation.Requests;
import io.github.isksss.swms.validation.Requests.*;
import jakarta.servlet.http.HttpServletRequest;

/**
 * API ごとの入出力（docs/04_API詳細仕様.md）。処理の順番は「ロール → ボディの解析（413・MALFORMED_JSON）→ 検証 → service」。
 * ロールの判定をボディの解析より先にするため、ボディは {@code @RequestBody} を使わず自分で読む。
 */
@RestController
public class ApiController {

    /** リクエストボディの上限（1 MiB）。 */
    static final int MAX_BODY_BYTES = 1 << 20;

    private final WmsService svc;
    private final JsonBody json;

    public ApiController(WmsService svc, JsonBody json) {
        this.svc = svc;
        this.json = json;
    }

    // ---------------------------------------------------------------
    // 共通
    // ---------------------------------------------------------------

    /** リクエスト受付時の現在時刻（UTC、マイクロ秒精度）。 */
    private static Instant now() {
        return Instant.now().truncatedTo(ChronoUnit.MICROS);
    }

    private static AuthUser user() {
        Authentication a = SecurityContextHolder.getContext().getAuthentication();
        return ((ApiAuthentication) a).getPrincipal();
    }

    private static void requireWrite(AuthUser u) {
        if (!u.canWrite()) {
            throw AppException.forbidden();
        }
    }

    private static void requireAdmin(AuthUser u) {
        if (!u.isAdmin()) {
            throw AppException.forbidden();
        }
    }

    /** ボディを上限付きで読む。上限を超えたら 413。 */
    private static byte[] readBody(HttpServletRequest req) {
        try {
            InputStream in = req.getInputStream();
            byte[] b = in.readNBytes(MAX_BODY_BYTES + 1);
            if (b.length > MAX_BODY_BYTES) {
                throw AppException.payloadTooLarge();
            }
            return b;
        } catch (IOException e) {
            throw new UncheckedIOException("ボディの読み込みに失敗しました", e);
        }
    }

    private <T> T decode(HttpServletRequest req, Class<T> type) {
        return json.decode(readBody(req), type);
    }

    private static QueryParams query(HttpServletRequest req) {
        return QueryParams.parse(req.getQueryString());
    }

    private static ResponseEntity<Object> ok(Object body) {
        return ResponseEntity.ok().contentType(MediaType.APPLICATION_JSON).body(body);
    }

    private static ResponseEntity<Object> created(Object body) {
        return ResponseEntity.status(HttpStatus.CREATED).contentType(MediaType.APPLICATION_JSON).body(body);
    }

    // ---------------------------------------------------------------
    // A01〜A03
    // ---------------------------------------------------------------

    @PostMapping("/api/v1/auth/login")
    public ResponseEntity<Object> login(HttpServletRequest req) {
        String[] v = decode(req, LoginRequest.class).validate();
        return ok(svc.login(v[0], v[1], now()));
    }

    @GetMapping("/health")
    public ResponseEntity<Object> health() {
        return ok(Health.UP);
    }

    @GetMapping("/health/db")
    public ResponseEntity<Object> healthDb() {
        try {
            svc.pingDb();
        } catch (RuntimeException e) {
            return ResponseEntity.status(HttpStatus.SERVICE_UNAVAILABLE).contentType(MediaType.APPLICATION_JSON)
                    .body(Health.DOWN);
        }
        return ok(Health.UP);
    }

    // ---------------------------------------------------------------
    // 商品（A04〜A07）
    // ---------------------------------------------------------------

    @GetMapping("/api/v1/items/{id}")
    public ResponseEntity<Object> getItem(@PathVariable String id) {
        Long itemId = Requests.pathId(id);
        if (itemId == null) {
            throw AppException.notFound();
        }
        return ok(svc.getItem(itemId));
    }

    @GetMapping("/api/v1/items")
    public ResponseEntity<Object> searchItems(HttpServletRequest req) {
        var s = Requests.itemSearch(query(req));
        return ok(svc.searchItems(s.filter(), s.paging()));
    }

    @PostMapping("/api/v1/items")
    public ResponseEntity<Object> createItem(HttpServletRequest req) {
        requireAdmin(user());
        var in = decode(req, ItemCreateRequest.class).validate(now());
        return created(svc.createItem(in));
    }

    @PutMapping("/api/v1/items/{id}")
    public ResponseEntity<Object> updateItem(@PathVariable String id, HttpServletRequest req) {
        requireAdmin(user());
        ItemUpdate in = decode(req, ItemUpdateRequest.class).validate(now());
        Long itemId = Requests.pathId(id);
        if (itemId == null) {
            throw AppException.notFound();
        }
        return ok(svc.updateItem(in.withItemId(itemId)));
    }

    // ---------------------------------------------------------------
    // 在庫（A08〜A10）
    // ---------------------------------------------------------------

    @GetMapping("/api/v1/inventories")
    public ResponseEntity<Object> searchInventories(HttpServletRequest req) {
        var s = Requests.inventorySearch(query(req));
        return ok(svc.searchInventories(user(), s.filter(), s.paging()));
    }

    @GetMapping("/api/v1/inventories/summary")
    public ResponseEntity<Object> inventorySummary(HttpServletRequest req) {
        var s = Requests.summarySearch(query(req));
        return ok(svc.inventorySummary(user(), s.warehouseId(), s.ownerId(), s.paging()));
    }

    @GetMapping("/api/v1/items/{id}/transactions")
    public ResponseEntity<Object> transactions(@PathVariable String id, HttpServletRequest req) {
        var p = Requests.transactionSearch(query(req));
        return ok(svc.transactions(user(), Requests.pathId(id), p.warehouseId(), p.from(), p.to(), p.paging()));
    }

    // ---------------------------------------------------------------
    // 入荷・移動（A11〜A13）
    // ---------------------------------------------------------------

    @PostMapping("/api/v1/inbound-plans")
    public ResponseEntity<Object> createInboundPlan(HttpServletRequest req) {
        AuthUser u = user();
        requireWrite(u);
        var in = decode(req, InboundPlanRequest.class).validate(u.userId(), now());
        return created(svc.createInboundPlan(u, in));
    }

    @PostMapping("/api/v1/inbound-plans/{id}/receipts")
    public ResponseEntity<Object> receive(@PathVariable String id, HttpServletRequest req) {
        AuthUser u = user();
        requireWrite(u);
        var lines = decode(req, ReceiptRequest.class).validate();
        return ok(svc.receive(u, Requests.pathId(id), lines, now()));
    }

    @PostMapping("/api/v1/inventory-moves")
    public ResponseEntity<Object> move(HttpServletRequest req) {
        AuthUser u = user();
        requireWrite(u);
        var in = decode(req, MoveRequestBody.class).validate();
        return ok(svc.move(u, in, now()));
    }

    // ---------------------------------------------------------------
    // 出荷（A14〜A20）
    // ---------------------------------------------------------------

    @PostMapping("/api/v1/outbound-orders")
    public ResponseEntity<Object> createOrder(HttpServletRequest req) {
        AuthUser u = user();
        requireWrite(u);
        var in = decode(req, OrderRequest.class).validate(u.userId(), now());
        return created(svc.createOrder(u, in));
    }

    @PostMapping("/api/v1/outbound-orders/bulk")
    public ResponseEntity<Object> bulkCreateOrders(HttpServletRequest req) {
        AuthUser u = user();
        requireWrite(u);
        var orders = decode(req, BulkOrderRequest.class).validate(u.userId(), now());
        return created(svc.bulkCreateOrders(u, orders));
    }

    @GetMapping("/api/v1/outbound-orders/{id}")
    public ResponseEntity<Object> getOrder(@PathVariable String id) {
        return ok(svc.getOrder(user(), Requests.pathId(id)));
    }

    @GetMapping("/api/v1/outbound-orders")
    public ResponseEntity<Object> searchOrders(HttpServletRequest req) {
        var s = Requests.orderSearch(query(req));
        return ok(svc.searchOrders(user(), s.filter(), s.paging()));
    }

    @PostMapping("/api/v1/outbound-orders/{id}/allocate")
    public ResponseEntity<Object> allocate(@PathVariable String id) {
        AuthUser u = user();
        requireWrite(u);
        return ok(svc.allocate(u, Requests.pathId(id), now()));
    }

    @PostMapping("/api/v1/outbound-orders/{id}/ship")
    public ResponseEntity<Object> ship(@PathVariable String id) {
        AuthUser u = user();
        requireWrite(u);
        return ok(svc.ship(u, Requests.pathId(id), now()));
    }

    @PostMapping("/api/v1/outbound-orders/{id}/cancel")
    public ResponseEntity<Object> cancel(@PathVariable String id) {
        AuthUser u = user();
        requireWrite(u);
        return ok(svc.cancel(u, Requests.pathId(id), now()));
    }
}
