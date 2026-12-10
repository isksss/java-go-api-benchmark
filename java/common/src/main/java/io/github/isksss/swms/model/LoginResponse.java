package io.github.isksss.swms.model;

/** A01 ログインのレスポンス。 */
public record LoginResponse(String accessToken, String tokenType, long expiresIn) {
}
