package io.github.isksss.swms.validation;

import io.github.isksss.swms.error.AppException;
import tools.jackson.core.JacksonException;
import tools.jackson.databind.json.JsonMapper;

/**
 * JSON のボディを読み込む。構文・型の誤り（文字列の数値、数値の文字列、小数の整数、
 * 文字列の真偽値、long の桁あふれ、末尾の余計なデータなど）は 400 MALFORMED_JSON。
 * 型の厳密さは {@link io.github.isksss.swms.web.JsonConfig} の JsonMapper の設定による。
 */
public final class JsonBody {

    private final JsonMapper mapper;

    public JsonBody(JsonMapper mapper) {
        this.mapper = mapper;
    }

    public <T> T decode(byte[] body, Class<T> type) {
        T v;
        try {
            v = mapper.readValue(body, type);
        } catch (JacksonException | IllegalArgumentException e) {
            throw AppException.malformedJson();
        }
        if (v == null) { // ボディが null
            throw AppException.malformedJson();
        }
        return v;
    }
}
