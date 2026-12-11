package io.github.isksss.swms.web;

import java.util.List;

import org.springframework.security.authentication.AbstractAuthenticationToken;

import io.github.isksss.swms.auth.AuthUser;

/** JWT の検証を通った利用者。ロールの判定は API ごとに handler で行う（403 の判定順のため）。 */
public final class ApiAuthentication extends AbstractAuthenticationToken {

    private final AuthUser user;

    public ApiAuthentication(AuthUser user) {
        super(List.of());
        this.user = user;
        setAuthenticated(true);
    }

    @Override
    public Object getCredentials() {
        return "";
    }

    @Override
    public AuthUser getPrincipal() {
        return user;
    }
}
