package io.github.isksss.swms.service;

import java.util.function.Function;

/**
 * DB 接続とトランザクションの境界。実装は J-JDBC（JdbcClient）と J-JPA（Spring Data JPA）がそれぞれ持つ。
 */
public interface Store {

    /**
     * 接続を1本取り、トランザクションを張らずに（自動コミットで）fn を実行する。
     * 接続の取得待ちがタイムアウトしたら、原因に {@link java.sql.SQLTransientConnectionException} を含む例外を投げる。
     */
    <T> T read(Function<Queries, T> fn);

    /** 接続を1本取り、1つのトランザクションで fn を実行する。fn が例外を投げたらロールバックする。 */
    <T> T tx(Function<Queries, T> fn);
}
