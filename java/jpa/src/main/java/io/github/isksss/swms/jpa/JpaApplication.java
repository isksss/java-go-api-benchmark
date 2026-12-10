package io.github.isksss.swms.jpa;

import java.util.TimeZone;

import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;

/**
 * J-JPA: Spring Boot + Spring MVC（Tomcat）+ 仮想スレッド + Spring Data JPA（Hibernate）+ PgJDBC + HikariCP。
 * HTTP・認証・検証・service は common、この実装は repository（{@link JpaStore}・{@link JpaQueries}・エンティティ）だけを持つ。
 */
@SpringBootApplication(scanBasePackages = "io.github.isksss.swms")
public class JpaApplication {

    public static void main(String[] args) {
        // アプリと DB セッションのタイムゾーンは UTC（PgJDBC は JVM のタイムゾーンをセッションに設定する）
        TimeZone.setDefault(TimeZone.getTimeZone("UTC"));
        SpringApplication.run(JpaApplication.class, args);
    }
}
