package io.github.isksss.swms.auth;

import java.util.List;

/** JWT から取り出した利用者（docs/03_API共通仕様.md の認証・認可）。 */
public record AuthUser(long userId, String role, List<Long> whs) {

    public static final String ADMIN = "ADMIN";
    public static final String OPERATOR = "OPERATOR";
    public static final String VIEWER = "VIEWER";

    /** 倉庫スコープの判定。ADMIN は全倉庫を扱える。 */
    public boolean canAccessWarehouse(long warehouseId) {
        if (ADMIN.equals(role)) {
            return true;
        }
        for (Long w : whs) {
            if (w == warehouseId) {
                return true;
            }
        }
        return false;
    }

    /** 入荷・移動・出荷の更新系を実行できるか。 */
    public boolean canWrite() {
        return ADMIN.equals(role) || OPERATOR.equals(role);
    }

    /** 商品マスタの登録・更新を実行できるか。 */
    public boolean isAdmin() {
        return ADMIN.equals(role);
    }

    public static boolean validRole(Object role) {
        return ADMIN.equals(role) || OPERATOR.equals(role) || VIEWER.equals(role);
    }
}
