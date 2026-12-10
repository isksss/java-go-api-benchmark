package io.github.isksss.swms.web;

import org.springframework.boot.web.servlet.FilterRegistrationBean;
import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.core.Ordered;
import org.springframework.core.env.Environment;

import io.github.isksss.swms.auth.JwtIssuer;
import io.github.isksss.swms.auth.Passwords;
import io.github.isksss.swms.service.Store;
import io.github.isksss.swms.service.WmsService;
import io.github.isksss.swms.validation.JsonBody;
import tools.jackson.databind.json.JsonMapper;

/**
 * 実装で共通の Bean。各アプリ（J-JDBC・J-JPA）は {@link Store} の Bean を1つ用意する。
 */
@Configuration(proxyBeanMethods = false)
public class CommonConfig {

    @Bean
    JsonMapper jsonMapper() {
        return JsonConfig.jsonMapper();
    }

    @Bean
    JsonBody jsonBody(JsonMapper mapper) {
        return new JsonBody(mapper);
    }

    /** JWT_SECRET は32バイト以上（docs/03_API共通仕様.md）。 */
    @Bean
    JwtIssuer jwtIssuer(Environment env) {
        String secret = env.getProperty("JWT_SECRET", "");
        if (secret.getBytes(java.nio.charset.StandardCharsets.UTF_8).length < 32) {
            throw new IllegalStateException("JWT_SECRET は32バイト以上にしてください");
        }
        return new JwtIssuer(secret);
    }

    @Bean
    WmsService wmsService(Store store, JwtIssuer jwtIssuer) {
        return new WmsService(store, jwtIssuer, new Passwords());
    }

    /** リクエストIDとアクセスログ。Spring Security より前（最初）に置く。 */
    @Bean
    FilterRegistrationBean<AccessLogFilter> accessLogFilter() {
        FilterRegistrationBean<AccessLogFilter> r = new FilterRegistrationBean<>(new AccessLogFilter());
        r.setOrder(Ordered.HIGHEST_PRECEDENCE);
        r.addUrlPatterns("/*");
        return r;
    }
}
