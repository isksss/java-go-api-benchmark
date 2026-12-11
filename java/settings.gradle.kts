// Java 実装（docs/06_実装バリエーションと実装ルール.md）
// common: 実装で共通の層（HTTP・認証・検証・service・repository のインターフェース）
// jdbc:   J-JDBC（JdbcClient）
// jpa:    J-JPA（Spring Data JPA）
pluginManagement {
    repositories {
        gradlePluginPortal()
        mavenCentral()
    }
}

dependencyResolutionManagement {
    repositories {
        mavenCentral()
    }
}

rootProject.name = "swms-java"

include("common", "jdbc", "jpa")
