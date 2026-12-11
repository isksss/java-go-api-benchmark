import org.springframework.boot.gradle.plugin.SpringBootPlugin

// 実装で共通の層。J-JDBC・J-JPA はこれに repository（Store の実装）を足して Spring Boot アプリにする。
plugins {
    `java-library`
    id("org.springframework.boot") apply false
}

dependencies {
    api(platform(SpringBootPlugin.BOM_COORDINATES))
    api("org.springframework.boot:spring-boot-starter-webmvc")
    api("org.springframework.boot:spring-boot-starter-security-oauth2-resource-server")
    // SQLSTATE と制約名を取り出すため（リトライ・エラーの判定）
    implementation("org.postgresql:postgresql")
}
