package io.github.isksss.swms.validation;

import java.net.URLDecoder;
import java.nio.charset.StandardCharsets;
import java.util.HashMap;
import java.util.Map;
import java.util.regex.Pattern;

/**
 * クエリパラメータ。Go の url.Values と同じく、同じ名前が複数あれば最初の値を使う。
 * 解釈できない組（不正な % エスケープ、セミコロンを含む組）は捨てる。
 */
public final class QueryParams {

    private static final Pattern INTEGER = Pattern.compile("-?[0-9]+");

    private final Map<String, String> first;

    private QueryParams(Map<String, String> first) {
        this.first = first;
    }

    /** 生のクエリ文字列（? のあと）を解釈する。null なら空。 */
    public static QueryParams parse(String rawQuery) {
        Map<String, String> m = new HashMap<>();
        if (rawQuery != null && !rawQuery.isEmpty()) {
            int start = 0;
            while (start <= rawQuery.length()) {
                int amp = rawQuery.indexOf('&', start);
                int end = amp < 0 ? rawQuery.length() : amp;
                String pair = rawQuery.substring(start, end);
                start = end + 1;
                if (pair.isEmpty() || pair.indexOf(';') >= 0) {
                    if (amp < 0) {
                        break;
                    }
                    continue;
                }
                int eq = pair.indexOf('=');
                String k = eq < 0 ? pair : pair.substring(0, eq);
                String v = eq < 0 ? "" : pair.substring(eq + 1);
                try {
                    k = unescape(k);
                    v = unescape(v);
                    m.putIfAbsent(k, v);
                } catch (IllegalArgumentException e) {
                    // Go と同じく、この組だけ捨てる
                }
                if (amp < 0) {
                    break;
                }
            }
        }
        return new QueryParams(m);
    }

    private static String unescape(String s) {
        if (s.indexOf('%') < 0 && s.indexOf('+') < 0) {
            return s;
        }
        // % のあとは16進2桁でなければならない
        for (int i = s.indexOf('%'); i >= 0; i = s.indexOf('%', i + 1)) {
            if (i + 2 >= s.length() || Character.digit(s.charAt(i + 1), 16) < 0
                    || Character.digit(s.charAt(i + 2), 16) < 0) {
                throw new IllegalArgumentException("不正なエスケープ");
            }
        }
        return URLDecoder.decode(s, StandardCharsets.UTF_8);
    }

    String raw(String name) {
        return first.get(name);
    }

    boolean has(String name) {
        return first.containsKey(name);
    }

    /** 数値のクエリ値。数値として解釈できなければ INVALID_FORMAT、long に収まらなければ OUT_OF_RANGE。 */
    Long integer(Checker c, String name, boolean required, long min, long max) {
        String s = c.str(name, raw(name), required, 0, null);
        if (s == null) {
            return null;
        }
        if (!INTEGER.matcher(s).matches()) {
            c.add(name, Checker.INVALID_FORMAT);
            return null;
        }
        long n;
        try {
            n = Long.parseLong(s);
        } catch (NumberFormatException e) { // 桁あふれ
            c.add(name, Checker.OUT_OF_RANGE);
            return null;
        }
        return c.integer(name, n, true, min, max);
    }

    long longValue(Checker c, String name, boolean required, long min, long max) {
        Long n = integer(c, name, required, min, max);
        return n == null ? 0 : n;
    }

    String str(Checker c, String name, int maxLen) {
        return c.str(name, raw(name), false, maxLen, null);
    }

    String enumValue(Checker c, String name, String... values) {
        return c.enumValue(name, raw(name), false, values);
    }

    /** page（既定 1、1〜10000）と size（既定 50、1〜200）。 */
    long[] paging(Checker c) {
        long page = 1;
        long size = 50;
        if (has("page")) {
            page = longValue(c, "page", true, 1, 10000);
        }
        if (has("size")) {
            size = longValue(c, "size", true, 1, 200);
        }
        return new long[] {page, size};
    }
}
