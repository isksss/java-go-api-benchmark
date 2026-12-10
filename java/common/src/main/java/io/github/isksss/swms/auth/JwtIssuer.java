package io.github.isksss.swms.auth;

import java.nio.charset.StandardCharsets;
import java.security.GeneralSecurityException;
import java.util.Base64;
import java.util.List;

import javax.crypto.Mac;
import javax.crypto.spec.SecretKeySpec;

/**
 * JWT（HS256）の発行。ヘッダーとクレームのキーの順番を仕様どおりにするため、JSON は自分で組み立てる。
 * 検証は Spring Security（NimbusJwtDecoder）で行う（{@code web.SecurityConfig}）。
 */
public final class JwtIssuer {

    public static final String ISSUER = "swms";
    public static final long EXPIRES_IN = 3600;

    private static final Base64.Encoder B64 = Base64.getUrlEncoder().withoutPadding();
    private static final String HEADER = B64.encodeToString("{\"alg\":\"HS256\",\"typ\":\"JWT\"}".getBytes(StandardCharsets.UTF_8));

    private final SecretKeySpec key;

    public JwtIssuer(String secret) {
        this.key = new SecretKeySpec(secret.getBytes(StandardCharsets.UTF_8), "HmacSHA256");
    }

    public SecretKeySpec key() {
        return key;
    }

    /** トークンを発行する。クレームは iss, sub, role, whs, iat, exp の順。ADMIN の whs は空配列。 */
    public String issue(long userId, String role, List<Long> whs, long nowEpochSecond) {
        StringBuilder p = new StringBuilder(128);
        p.append("{\"iss\":\"").append(ISSUER)
                .append("\",\"sub\":\"").append(userId)
                .append("\",\"role\":\"").append(role)
                .append("\",\"whs\":[");
        if (!AuthUser.ADMIN.equals(role) && whs != null) {
            for (int i = 0; i < whs.size(); i++) {
                if (i > 0) {
                    p.append(',');
                }
                p.append(whs.get(i).longValue());
            }
        }
        p.append("],\"iat\":").append(nowEpochSecond)
                .append(",\"exp\":").append(nowEpochSecond + EXPIRES_IN).append('}');
        String signingInput = HEADER + "." + B64.encodeToString(p.toString().getBytes(StandardCharsets.UTF_8));
        try {
            Mac mac = Mac.getInstance("HmacSHA256");
            mac.init(key);
            byte[] sig = mac.doFinal(signingInput.getBytes(StandardCharsets.US_ASCII));
            return signingInput + "." + B64.encodeToString(sig);
        } catch (GeneralSecurityException e) {
            throw new IllegalStateException("JWT の署名に失敗しました", e);
        }
    }
}
