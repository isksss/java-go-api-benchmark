package io.github.isksss.swms.service;

import java.sql.SQLException;
import java.sql.SQLTransientConnectionException;

import org.postgresql.util.PSQLException;
import org.postgresql.util.ServerErrorMessage;

import io.github.isksss.swms.error.AppException;

/** DB のエラーの判定（docs/03_API共通仕様.md のトランザクションとロック）。 */
public final class DbErrors {

    static final String DEADLOCK = "40P01";
    static final String UNIQUE_VIOLATION = "23505";
    static final String LOCK_NOT_AVAILABLE = "55P03";
    static final String QUERY_CANCELED = "57014";

    static final String INVENTORY_KEY_CONSTRAINT = "uq_inventories_key";

    private DbErrors() {
    }

    /** 原因をたどって最初の SQLException を返す。 */
    static SQLException sqlException(Throwable e) {
        for (Throwable t = e; t != null; t = t.getCause()) {
            if (t instanceof SQLException s) {
                return s;
            }
            if (t.getCause() == t) {
                break;
            }
        }
        return null;
    }

    static String sqlState(Throwable e) {
        SQLException s = sqlException(e);
        return s == null ? null : s.getSQLState();
    }

    static String constraint(Throwable e) {
        for (Throwable t = e; t != null; t = t.getCause()) {
            if (t instanceof PSQLException p) {
                ServerErrorMessage m = p.getServerErrorMessage();
                return m == null ? null : m.getConstraint();
            }
            if (t.getCause() == t) {
                break;
            }
        }
        return null;
    }

    /** 一意制約違反か。 */
    public static boolean isUniqueViolation(Throwable e) {
        return UNIQUE_VIOLATION.equals(sqlState(e));
    }

    /** トランザクションをやり直す対象か（デッドロック、在庫行の同時作成）。 */
    static boolean retryable(Throwable e) {
        String state = sqlState(e);
        if (DEADLOCK.equals(state)) {
            return true;
        }
        return UNIQUE_VIOLATION.equals(state) && INVENTORY_KEY_CONSTRAINT.equals(constraint(e));
    }

    /** 接続プールの取得待ちタイムアウトか（HikariCP は SQLTransientConnectionException を投げる）。 */
    static boolean poolTimeout(Throwable e) {
        for (Throwable t = e; t != null; t = t.getCause()) {
            if (t instanceof SQLTransientConnectionException) {
                return true;
            }
            if (t.getCause() == t) {
                break;
            }
        }
        return false;
    }

    /** DB のエラーを API のエラーにする。該当しなければそのまま返す（500 になる）。 */
    static RuntimeException toAppException(RuntimeException e) {
        if (e instanceof AppException) {
            return e;
        }
        if (poolTimeout(e)) {
            return AppException.serviceUnavailable(e);
        }
        String state = sqlState(e);
        if (LOCK_NOT_AVAILABLE.equals(state)) {
            return AppException.lockTimeout();
        }
        if (QUERY_CANCELED.equals(state)) {
            return AppException.serviceUnavailable(e);
        }
        return e;
    }
}
