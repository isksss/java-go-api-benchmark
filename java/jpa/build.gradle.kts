import org.springframework.boot.gradle.plugin.SpringBootPlugin

// J-JPA: Spring Boot + Spring MVC（Tomcat）+ 仮想スレッド + Spring Data JPA（Hibernate）+ PgJDBC + HikariCP
plugins {
    java
    id("org.springframework.boot")
}

dependencies {
    implementation(platform(SpringBootPlugin.BOM_COORDINATES))
    implementation(project(":common"))
    implementation("org.springframework.boot:spring-boot-starter-data-jpa")
    runtimeOnly("org.postgresql:postgresql")
}

tasks.bootJar {
    archiveFileName = "j-jpa.jar"
}

tasks.jar {
    enabled = false
}
