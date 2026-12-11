package io.github.isksss.swms.web;

import java.io.IOException;
import java.time.Instant;
import java.util.UUID;

import org.slf4j.Logger;
import org.slf4j.LoggerFactory;
import org.springframework.web.util.UriUtils;

import jakarta.servlet.Filter;
import jakarta.servlet.FilterChain;
import jakarta.servlet.ServletException;
import jakarta.servlet.ServletRequest;
import jakarta.servlet.ServletResponse;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;

/**
 * リクエストID（X-Request-Id）とアクセスログ（1リクエスト1行のJSON、docs/03_API共通仕様.md のログ）。
 * 404・405・401 も含めて全リクエストを対象にするため、フィルターの先頭に置く。
 */
public final class AccessLogFilter implements Filter {

    public static final String HEADER_REQUEST_ID = "X-Request-Id";

    private static final Logger ACCESS = LoggerFactory.getLogger("ACCESS");

    @Override
    public void doFilter(ServletRequest request, ServletResponse response, FilterChain chain)
            throws IOException, ServletException {
        HttpServletRequest req = (HttpServletRequest) request;
        HttpServletResponse res = (HttpServletResponse) response;
        long start = System.nanoTime();
        String requestId = req.getHeader(HEADER_REQUEST_ID);
        if (requestId == null || requestId.isEmpty()) {
            requestId = UUID.randomUUID().toString();
        }
        req.setAttribute(RequestAttrs.REQUEST_ID, requestId);
        res.setHeader(HEADER_REQUEST_ID, requestId);
        try {
            chain.doFilter(req, res);
        } finally {
            long durationMs = (System.nanoTime() - start) / 1_000_000;
            Object userId = req.getAttribute(RequestAttrs.USER_ID);
            ACCESS.info(line(requestId, req.getMethod(), path(req), res.getStatus(), durationMs, userId));
        }
    }

    /** クエリ文字列を含まない、デコード済みのパス（Go の r.URL.Path と同じ）。 */
    private static String path(HttpServletRequest req) {
        String uri = req.getRequestURI();
        if (uri.indexOf('%') < 0) {
            return uri;
        }
        try {
            return UriUtils.decode(uri, java.nio.charset.StandardCharsets.UTF_8);
        } catch (IllegalArgumentException e) {
            return uri;
        }
    }

    static String line(String requestId, String method, String path, int status, long durationMs, Object userId) {
        StringBuilder b = new StringBuilder(192);
        b.append("{\"ts\":\"").append(JsonConfig.TIMESTAMP.format(Instant.now()))
                .append("\",\"level\":\"INFO\",\"requestId\":");
        appendString(b, requestId);
        b.append(",\"method\":");
        appendString(b, method);
        b.append(",\"path\":");
        appendString(b, path);
        b.append(",\"status\":").append(status)
                .append(",\"durationMs\":").append(durationMs)
                .append(",\"userId\":").append(userId == null ? "null" : userId.toString())
                .append('}');
        return b.toString();
    }

    /** JSON の文字列としてエスケープして追加する。 */
    static void appendString(StringBuilder b, String s) {
        b.append('"');
        for (int i = 0; i < s.length(); i++) {
            char c = s.charAt(i);
            switch (c) {
                case '"' -> b.append("\\\"");
                case '\\' -> b.append("\\\\");
                case '\n' -> b.append("\\n");
                case '\r' -> b.append("\\r");
                case '\t' -> b.append("\\t");
                default -> {
                    if (c < 0x20) {
                        b.append(String.format("\\u%04x", (int) c));
                    } else {
                        b.append(c);
                    }
                }
            }
        }
        b.append('"');
    }
}
