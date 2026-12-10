# Java の2実装（jdbc / jpa）を1つの Dockerfile でビルドする。MODULE で実装を選ぶ。
#   docker build --build-arg MODULE=jdbc -t swms-j-jdbc java/
# docs/06: Spring Boot の実行可能JAR を Eclipse Temurin の JRE イメージで java -jar する。
# ランタイム設定は -XX:MaxRAMPercentage=75 だけ（GC は既定の G1）。
FROM eclipse-temurin:25.0.5.1_2-jdk AS build
ARG MODULE
WORKDIR /src
COPY . .
RUN test -n "$MODULE" && ./gradlew --no-daemon -q :$MODULE:bootJar && cp $MODULE/build/libs/j-$MODULE.jar /app.jar

FROM eclipse-temurin:25.0.5.1_2-jre
COPY --from=build /app.jar /app.jar
ENV TZ=UTC PORT=8080
EXPOSE 8080
ENTRYPOINT ["java", "-XX:MaxRAMPercentage=75", "-jar", "/app.jar"]
