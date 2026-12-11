import org.springframework.boot.gradle.plugin.SpringBootPlugin

// J-JDBC: Spring Boot + Spring MVC（Tomcat）+ 仮想スレッド + JdbcClient + PgJDBC + HikariCP
plugins {
    java
    id("org.springframework.boot")
}

dependencies {
    implementation(platform(SpringBootPlugin.BOM_COORDINATES))
    implementation(project(":common"))
    implementation("org.springframework.boot:spring-boot-starter-jdbc")
    runtimeOnly("org.postgresql:postgresql")
}

tasks.bootJar {
    archiveFileName = "j-jdbc.jar"
}

tasks.jar {
    enabled = false
}
