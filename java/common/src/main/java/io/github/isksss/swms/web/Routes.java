package io.github.isksss.swms.web;

import java.util.ArrayList;
import java.util.List;

import org.springframework.http.HttpMethod;
import org.springframework.security.web.servlet.util.matcher.PathPatternRequestMatcher;
import org.springframework.security.web.util.matcher.OrRequestMatcher;
import org.springframework.security.web.util.matcher.RequestMatcher;

/**
 * docs/04_API詳細仕様.md の API 一覧。認証が必要な API だけを Spring Security の対象にする
 * （未定義のパス・メソッドは 404・405 を認証より先に返すため）。
 */
public final class Routes {

    public record Route(HttpMethod method, String path, boolean auth) {
    }

    public static final List<Route> ALL = List.of(
            new Route(HttpMethod.POST, "/api/v1/auth/login", false),
            new Route(HttpMethod.GET, "/health", false),
            new Route(HttpMethod.GET, "/health/db", false),
            new Route(HttpMethod.GET, "/api/v1/items/{id}", true),
            new Route(HttpMethod.GET, "/api/v1/items", true),
            new Route(HttpMethod.POST, "/api/v1/items", true),
            new Route(HttpMethod.PUT, "/api/v1/items/{id}", true),
            new Route(HttpMethod.GET, "/api/v1/inventories", true),
            new Route(HttpMethod.GET, "/api/v1/inventories/summary", true),
            new Route(HttpMethod.GET, "/api/v1/items/{id}/transactions", true),
            new Route(HttpMethod.POST, "/api/v1/inbound-plans", true),
            new Route(HttpMethod.POST, "/api/v1/inbound-plans/{id}/receipts", true),
            new Route(HttpMethod.POST, "/api/v1/inventory-moves", true),
            new Route(HttpMethod.POST, "/api/v1/outbound-orders", true),
            new Route(HttpMethod.POST, "/api/v1/outbound-orders/bulk", true),
            new Route(HttpMethod.GET, "/api/v1/outbound-orders/{id}", true),
            new Route(HttpMethod.GET, "/api/v1/outbound-orders", true),
            new Route(HttpMethod.POST, "/api/v1/outbound-orders/{id}/allocate", true),
            new Route(HttpMethod.POST, "/api/v1/outbound-orders/{id}/ship", true),
            new Route(HttpMethod.POST, "/api/v1/outbound-orders/{id}/cancel", true));

    private Routes() {
    }

    /** 認証が必要な API（メソッドとパスの組）に一致する RequestMatcher。 */
    public static RequestMatcher authenticated() {
        PathPatternRequestMatcher.Builder b = PathPatternRequestMatcher.withDefaults();
        List<RequestMatcher> ms = new ArrayList<>();
        for (Route r : ALL) {
            if (r.auth()) {
                ms.add(b.matcher(r.method(), r.path()));
            }
        }
        return new OrRequestMatcher(ms);
    }
}
