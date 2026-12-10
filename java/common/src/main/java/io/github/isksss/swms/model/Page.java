package io.github.isksss.swms.model;

import java.util.List;

/** ページング形式のレスポンス。 */
public record Page<T>(List<T> items, long page, long size, long totalCount) {
}
