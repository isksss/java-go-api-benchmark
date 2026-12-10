package io.github.isksss.swms.model;

import java.math.BigDecimal;
import java.math.RoundingMode;

/** DB の値をレスポンスの値にする補助。 */
public final class Models {

    private Models() {
    }

    /** DB の lot_no の '' を null にする。 */
    public static String lotNo(String s) {
        return s == null || s.isEmpty() ? null : s;
    }

    /** 金額を小数2桁の文字列にする（numeric(12,2) なので切り捨ては起きない）。 */
    public static String decimal2(BigDecimal v) {
        if (v == null) {
            return "0.00";
        }
        return v.setScale(2, RoundingMode.DOWN).toPlainString();
    }

    /** 検証済みの金額文字列（例: "1", "1.5"）を小数2桁にそろえる。 */
    public static String normalizeDecimal2(String s) {
        int dot = s.indexOf('.');
        String intPart = dot < 0 ? s : s.substring(0, dot);
        StringBuilder frac = new StringBuilder(dot < 0 ? "" : s.substring(dot + 1));
        while (frac.length() < 2) {
            frac.append('0');
        }
        return intPart + "." + frac;
    }
}
