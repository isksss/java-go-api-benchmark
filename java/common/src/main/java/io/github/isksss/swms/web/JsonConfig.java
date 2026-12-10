package io.github.isksss.swms.web;

import java.time.Instant;
import java.time.LocalDate;
import java.time.ZoneOffset;
import java.time.format.DateTimeFormatter;

import tools.jackson.core.JsonGenerator;
import tools.jackson.databind.DeserializationFeature;
import tools.jackson.databind.MapperFeature;
import tools.jackson.databind.SerializationContext;
import tools.jackson.databind.ValueSerializer;
import tools.jackson.databind.cfg.CoercionAction;
import tools.jackson.databind.cfg.CoercionInputShape;
import tools.jackson.databind.json.JsonMapper;
import tools.jackson.databind.module.SimpleModule;
import tools.jackson.databind.type.LogicalType;

/**
 * JSON の設定（docs/03_API共通仕様.md の JSON）。
 *
 * <ul>
 * <li>出力: キーはレコードのコンポーネントの順番、null も出す、日時は UTC・ミリ秒3桁、日付は YYYY-MM-DD</li>
 * <li>入力: 型の変換（"1" → 数値、1 → 文字列、1.5 → 整数、"true" → 真偽値 など）をしない。未知のキーは無視する。
 * キーの大文字・小文字は区別しない（Go の encoding/json と同じ）</li>
 * </ul>
 */
public final class JsonConfig {

    /** 日時: "2026-12-10T01:23:45.678Z"（ミリ秒未満は切り捨て）。 */
    public static final DateTimeFormatter TIMESTAMP =
            DateTimeFormatter.ofPattern("uuuu-MM-dd'T'HH:mm:ss.SSS'Z'").withZone(ZoneOffset.UTC);

    private JsonConfig() {
    }

    public static JsonMapper jsonMapper() {
        SimpleModule module = new SimpleModule("swms");
        module.addSerializer(Instant.class, new ValueSerializer<Instant>() {
            @Override
            public void serialize(Instant value, JsonGenerator gen, SerializationContext ctxt) {
                gen.writeString(TIMESTAMP.format(value));
            }
        });
        module.addSerializer(LocalDate.class, new ValueSerializer<LocalDate>() {
            @Override
            public void serialize(LocalDate value, JsonGenerator gen, SerializationContext ctxt) {
                gen.writeString(value.toString());
            }
        });
        return JsonMapper.builder()
                .addModule(module)
                .disable(MapperFeature.SORT_PROPERTIES_ALPHABETICALLY)
                .enable(MapperFeature.ACCEPT_CASE_INSENSITIVE_PROPERTIES)
                .disable(MapperFeature.ALLOW_COERCION_OF_SCALARS)
                .disable(DeserializationFeature.FAIL_ON_UNKNOWN_PROPERTIES)
                .disable(DeserializationFeature.ACCEPT_FLOAT_AS_INT)
                .disable(DeserializationFeature.ACCEPT_SINGLE_VALUE_AS_ARRAY)
                .disable(DeserializationFeature.UNWRAP_SINGLE_VALUE_ARRAYS)
                .disable(DeserializationFeature.ACCEPT_EMPTY_STRING_AS_NULL_OBJECT)
                .disable(DeserializationFeature.ACCEPT_EMPTY_ARRAY_AS_NULL_OBJECT)
                .enable(DeserializationFeature.FAIL_ON_TRAILING_TOKENS)
                .withCoercionConfigDefaults(cfg -> {
                    cfg.setCoercion(CoercionInputShape.String, CoercionAction.Fail);
                    cfg.setCoercion(CoercionInputShape.EmptyString, CoercionAction.Fail);
                    cfg.setCoercion(CoercionInputShape.Integer, CoercionAction.Fail);
                    cfg.setCoercion(CoercionInputShape.Float, CoercionAction.Fail);
                    cfg.setCoercion(CoercionInputShape.Boolean, CoercionAction.Fail);
                    cfg.setAcceptBlankAsEmpty(false);
                })
                .withCoercionConfig(LogicalType.Textual, cfg -> {
                    cfg.setCoercion(CoercionInputShape.Integer, CoercionAction.Fail);
                    cfg.setCoercion(CoercionInputShape.Float, CoercionAction.Fail);
                    cfg.setCoercion(CoercionInputShape.Boolean, CoercionAction.Fail);
                })
                .withCoercionConfig(LogicalType.Integer, cfg -> {
                    cfg.setCoercion(CoercionInputShape.String, CoercionAction.Fail);
                    cfg.setCoercion(CoercionInputShape.EmptyString, CoercionAction.Fail);
                    cfg.setCoercion(CoercionInputShape.Float, CoercionAction.Fail);
                    cfg.setCoercion(CoercionInputShape.Boolean, CoercionAction.Fail);
                })
                .withCoercionConfig(LogicalType.Boolean, cfg -> {
                    cfg.setCoercion(CoercionInputShape.String, CoercionAction.Fail);
                    cfg.setCoercion(CoercionInputShape.EmptyString, CoercionAction.Fail);
                    cfg.setCoercion(CoercionInputShape.Integer, CoercionAction.Fail);
                })
                .build();
    }
}
