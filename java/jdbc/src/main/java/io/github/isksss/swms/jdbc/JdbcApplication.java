package io.github.isksss.swms.jdbc;

import java.util.TimeZone;

import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;

/**
 * J-JDBC: Spring Boot + Spring MVC（Tomcat）+ 仮想スレッド + JdbcClient + PgJDBC + HikariCP。
 * HTTP・認証・検証・service は common、この実装は repository（{@link JdbcStore}）だけを持つ。
 */
@SpringBootApplication(scanBasePackages = "io.github.isksss.swms")
public class JdbcApplication {

    public static void main(String[] args) {
        // アプリと DB セッションのタイムゾーンは UTC（PgJDBC は JVM のタイムゾーンをセッションに設定する）
        TimeZone.setDefault(TimeZone.getTimeZone("UTC"));
        SpringApplication.run(JdbcApplication.class, args);
    }
}
