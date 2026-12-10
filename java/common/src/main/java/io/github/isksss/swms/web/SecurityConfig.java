package io.github.isksss.swms.web;

import java.io.IOException;
import java.time.Instant;
import java.util.ArrayList;
import java.util.List;
import java.util.Map;

import org.springframework.context.annotation.Bean;
import org.springframework.context.annotation.Configuration;
import org.springframework.security.config.annotation.web.builders.HttpSecurity;
import org.springframework.security.config.annotation.web.configuration.EnableWebSecurity;
import org.springframework.security.config.annotation.web.configurers.AbstractHttpConfigurer;
import org.springframework.security.config.http.SessionCreationPolicy;
import org.springframework.security.core.Authentication;
import org.springframework.security.core.context.SecurityContextHolder;
import org.springframework.security.oauth2.core.OAuth2Error;
import org.springframework.security.oauth2.core.OAuth2TokenValidator;
import org.springframework.security.oauth2.core.OAuth2TokenValidatorResult;
import org.springframework.security.oauth2.jose.jws.MacAlgorithm;
import org.springframework.security.oauth2.jwt.BadJwtException;
import org.springframework.security.oauth2.jwt.Jwt;
import org.springframework.security.oauth2.jwt.JwtClaimNames;
import org.springframework.security.oauth2.jwt.JwtDecoder;
import org.springframework.security.oauth2.jwt.MappedJwtClaimSetConverter;
import org.springframework.security.oauth2.jwt.NimbusJwtDecoder;
import org.springframework.security.oauth2.server.resource.web.authentication.BearerTokenAuthenticationFilter;
import org.springframework.security.web.AuthenticationEntryPoint;
import org.springframework.security.web.SecurityFilterChain;
import org.springframework.web.filter.OncePerRequestFilter;

import io.github.isksss.swms.auth.AuthUser;
import io.github.isksss.swms.auth.JwtIssuer;
import io.github.isksss.swms.error.AppException;
import jakarta.servlet.FilterChain;
import jakarta.servlet.ServletException;
import jakarta.servlet.http.HttpServletRequest;
import jakarta.servlet.http.HttpServletResponse;
import tools.jackson.databind.json.JsonMapper;

/**
 * 認証（docs/03_API共通仕様.md の認証（JWT））。Spring Security の OAuth2 Resource Server（NimbusJwtDecoder の HS256）を使う。
 *
 * <ul>
 * <li>認証が必要な API（{@link Routes}）だけを対象にする。未定義のパス・メソッドは MVC が 404・405 を返す</li>
 * <li>検証: 署名（HS256 のみ）、iss = swms、exp が現在時刻より後（猶予なし）、role・sub の形式</li>
 * <li>CSRF・セッション・リクエストキャッシュ・セキュリティヘッダーは使わない（Go の実装と処理をそろえる）</li>
 * </ul>
 */
@Configuration(proxyBeanMethods = false)
@EnableWebSecurity
public class SecurityConfig {

    @Bean
    JwtDecoder jwtDecoder(JwtIssuer issuer) {
        NimbusJwtDecoder nimbus = NimbusJwtDecoder.withSecretKey(issuer.key()).macAlgorithm(MacAlgorithm.HS256).build();
        // sub は文字列のまま受け取る（数値の sub は Go と同じく不正なトークンにする）
        nimbus.setClaimSetConverter(MappedJwtClaimSetConverter.withDefaults(Map.of(JwtClaimNames.SUB, v -> v)));
        nimbus.setJwtValidator(SecurityConfig::validate);
        return token -> {
            try {
                return nimbus.decode(token);
            } catch (BadJwtException e) {
                throw e;
            } catch (RuntimeException e) { // クレームの型の変換に失敗したときなども 401 にする
                throw new BadJwtException("invalid token", e);
            }
        };
    }

    private static final OAuth2TokenValidatorResult INVALID =
            OAuth2TokenValidatorResult.failure(new OAuth2Error("invalid_token"));

    /** iss・exp・role・sub・whs を確かめる（Go の auth.JWT.Verify と同じ条件）。 */
    static OAuth2TokenValidatorResult validate(Jwt jwt) {
        Map<String, Object> c = jwt.getClaims();
        if (!JwtIssuer.ISSUER.equals(c.get(JwtClaimNames.ISS))) {
            return INVALID;
        }
        Instant exp = jwt.getExpiresAt();
        if (exp == null || exp.getEpochSecond() <= Instant.now().getEpochSecond()) {
            return INVALID;
        }
        if (!AuthUser.validRole(c.get("role"))) {
            return INVALID;
        }
        if (!(c.get(JwtClaimNames.SUB) instanceof String sub)) {
            return INVALID;
        }
        try {
            Long.parseLong(sub);
        } catch (NumberFormatException e) {
            return INVALID;
        }
        if (whs(c.get("whs")) == null) {
            return INVALID;
        }
        return OAuth2TokenValidatorResult.success();
    }

    /** whs クレーム（整数の配列）。無い・null なら空。形式が違えば null。 */
    static List<Long> whs(Object v) {
        if (v == null) {
            return List.of();
        }
        if (!(v instanceof List<?> list)) {
            return null;
        }
        List<Long> out = new ArrayList<>(list.size());
        for (Object x : list) {
            if (x == null) {
                out.add(0L); // Go の encoding/json は null の要素を 0 にする
            } else if (x instanceof Long || x instanceof Integer) {
                out.add(((Number) x).longValue());
            } else {
                return null;
            }
        }
        return out;
    }

    static ApiAuthentication toAuthentication(Jwt jwt) {
        Map<String, Object> c = jwt.getClaims();
        return new ApiAuthentication(new AuthUser(Long.parseLong((String) c.get(JwtClaimNames.SUB)),
                (String) c.get("role"), whs(c.get("whs"))));
    }

    @Bean
    SecurityFilterChain apiSecurityFilterChain(HttpSecurity http, JwtDecoder decoder, JsonMapper mapper)
            throws Exception {
        AuthenticationEntryPoint unauthorized = (req, res, ex) -> ErrorAdvice.write(res, mapper,
                AppException.unauthorized());
        http.securityMatcher(Routes.authenticated())
                .authorizeHttpRequests(a -> a.anyRequest().authenticated())
                .oauth2ResourceServer(o -> o
                        .jwt(j -> j.decoder(decoder).jwtAuthenticationConverter(SecurityConfig::toAuthentication))
                        .authenticationEntryPoint(unauthorized))
                .exceptionHandling(e -> e.authenticationEntryPoint(unauthorized))
                .addFilterAfter(new UserIdFilter(), BearerTokenAuthenticationFilter.class)
                .csrf(AbstractHttpConfigurer::disable)
                .cors(AbstractHttpConfigurer::disable)
                .sessionManagement(s -> s.sessionCreationPolicy(SessionCreationPolicy.STATELESS))
                .requestCache(AbstractHttpConfigurer::disable)
                .headers(AbstractHttpConfigurer::disable)
                .anonymous(AbstractHttpConfigurer::disable)
                .logout(AbstractHttpConfigurer::disable)
                .formLogin(AbstractHttpConfigurer::disable)
                .httpBasic(AbstractHttpConfigurer::disable);
        return http.build();
    }

    /** 認証したユーザーの ID をアクセスログ用にリクエスト属性へ入れる。 */
    static final class UserIdFilter extends OncePerRequestFilter {
        @Override
        protected void doFilterInternal(HttpServletRequest request, HttpServletResponse response, FilterChain chain)
                throws ServletException, IOException {
            Authentication a = SecurityContextHolder.getContext().getAuthentication();
            if (a instanceof ApiAuthentication api) {
                request.setAttribute(RequestAttrs.USER_ID, api.getPrincipal().userId());
            }
            chain.doFilter(request, response);
        }
    }
}
