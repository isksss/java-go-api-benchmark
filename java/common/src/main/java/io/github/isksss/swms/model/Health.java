package io.github.isksss.swms.model;

/** ヘルスチェックのレスポンス。 */
public record Health(String status) {

    public static final Health UP = new Health("UP");
    public static final Health DOWN = new Health("DOWN");
}
