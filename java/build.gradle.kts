plugins {
    id("org.springframework.boot") version "4.2.0" apply false
}

subprojects {
    group = "io.github.isksss.swms"
    version = "0.0.1"

    plugins.withType<JavaPlugin> {
        // JDK は mise で入れた Temurin 25 を使う（toolchain の自動取得はしない）
        tasks.withType<JavaCompile>().configureEach {
            options.release = 25
            options.encoding = "UTF-8"
            options.compilerArgs.addAll(listOf("-parameters", "-Xlint:all,-serial,-processing"))
        }
    }
}
