package io.github.isksss.swms.validation;

import java.time.DateTimeException;
import java.time.LocalDate;
import java.util.ArrayList;
import java.util.List;
import java.util.regex.Pattern;

import io.github.isksss.swms.error.AppException;
import io.github.isksss.swms.error.Detail;

/**
 * 検証エラーを集める（docs/03_API共通仕様.md の検証エラーの reason）。
 * 1項目につき最初の1つだけを記録する（REQUIRED → INVALID_FORMAT → TOO_LONG → OUT_OF_RANGE）。
 * 検証を通らなかった項目は null（または 0・false）を返す。
 */
final class Checker {

    static final String REQUIRED = "REQUIRED";
    static final String INVALID_FORMAT = "INVALID_FORMAT";
    static final String TOO_LONG = "TOO_LONG";
    static final String OUT_OF_RANGE = "OUT_OF_RANGE";
    static final String DUPLICATE_VALUE = "DUPLICATE_VALUE";
    static final String REQUIRED_ONE_OF = "REQUIRED_ONE_OF";

    static final long MAX_INT32 = Integer.MAX_VALUE;
    static final long MAX_INT64 = Long.MAX_VALUE;

    private static final Pattern DATE = Pattern.compile("[0-9]{4}-[0-9]{2}-[0-9]{2}");

    private final List<Detail> details = new ArrayList<>();

    void add(String field, String reason) {
        details.add(new Detail(field, reason));
    }

    /** エラーがあれば 400 VALIDATION_ERROR を投げる。 */
    void throwIfAny() {
        if (!details.isEmpty()) {
            throw AppException.validation(details);
        }
    }

    /** 文字列を検証する。null・空文字は REQUIRED（任意項目でも空文字は REQUIRED）。長さはコードポイント数。 */
    String str(String field, String v, boolean required, int maxLen, Pattern re) {
        if (v == null) {
            if (required) {
                add(field, REQUIRED);
            }
            return null;
        }
        if (v.isEmpty()) {
            add(field, REQUIRED);
        } else if (re != null && !re.matcher(v).matches()) {
            add(field, INVALID_FORMAT);
        } else if (maxLen > 0 && v.codePointCount(0, v.length()) > maxLen) {
            add(field, TOO_LONG);
        } else {
            return v;
        }
        return null;
    }

    /** 数値の範囲を検証する。 */
    Long integer(String field, Long v, boolean required, long min, long max) {
        if (v == null) {
            if (required) {
                add(field, REQUIRED);
            }
            return null;
        }
        if (v < min || v > max) {
            add(field, OUT_OF_RANGE);
            return null;
        }
        return v;
    }

    /** {@link #integer} の結果。検証を通らなければ 0。 */
    long longValue(String field, Long v, boolean required, long min, long max) {
        Long n = integer(field, v, required, min, max);
        return n == null ? 0 : n;
    }

    String enumValue(String field, String v, boolean required, String... values) {
        String s = str(field, v, required, 0, null);
        if (s == null) {
            return null;
        }
        for (String x : values) {
            if (x.equals(s)) {
                return s;
            }
        }
        add(field, INVALID_FORMAT);
        return null;
    }

    LocalDate date(String field, String v, boolean required) {
        String s = str(field, v, required, 0, null);
        if (s == null) {
            return null;
        }
        LocalDate d = parseDate(s);
        if (d == null) {
            add(field, INVALID_FORMAT);
        }
        return d;
    }

    boolean bool(String field, Boolean v, boolean required) {
        if (v == null) {
            if (required) {
                add(field, REQUIRED);
            }
            return false;
        }
        return v;
    }

    /** "YYYY-MM-DD" を厳密に解釈する（存在しない日付は null）。 */
    static LocalDate parseDate(String s) {
        if (s.length() != 10 || !DATE.matcher(s).matches()) {
            return null;
        }
        try {
            return LocalDate.of(Integer.parseInt(s, 0, 4, 10), Integer.parseInt(s, 5, 7, 10),
                    Integer.parseInt(s, 8, 10, 10));
        } catch (DateTimeException e) {
            return null;
        }
    }
}
