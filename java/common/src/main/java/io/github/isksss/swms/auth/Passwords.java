package io.github.isksss.swms.auth;

import org.springframework.security.crypto.bcrypt.BCryptPasswordEncoder;

/** パスワードの照合（bcrypt、コスト10）。 */
public final class Passwords {

    private final BCryptPasswordEncoder encoder = new BCryptPasswordEncoder(10);

    /** bcrypt のハッシュとパスワードを比べる。 */
    public boolean check(String hash, String password) {
        try {
            return encoder.matches(password, hash);
        } catch (IllegalArgumentException e) { // 72バイトを超えるパスワードなど
            return false;
        }
    }
}
