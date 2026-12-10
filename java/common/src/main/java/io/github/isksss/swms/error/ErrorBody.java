package io.github.isksss.swms.error;

import java.util.List;

/** エラーレスポンスのボディ（docs/03_API共通仕様.md）。 */
public record ErrorBody(String code, String message, List<Detail> details) {
}
