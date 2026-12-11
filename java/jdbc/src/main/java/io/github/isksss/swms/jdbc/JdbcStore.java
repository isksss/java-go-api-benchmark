package io.github.isksss.swms.jdbc;

import java.util.function.Function;

import org.springframework.jdbc.core.simple.JdbcClient;
import org.springframework.stereotype.Component;
import org.springframework.transaction.PlatformTransactionManager;
import org.springframework.transaction.TransactionDefinition;
import org.springframework.transaction.support.TransactionTemplate;

import io.github.isksss.swms.service.Queries;
import io.github.isksss.swms.service.Store;

/**
 * JdbcClient を使う Store（SQL共通版）。
 *
 * <ul>
 * <li>read: トランザクションを張らない（自動コミット）。PROPAGATION_SUPPORTS で接続を1本だけ使う</li>
 * <li>tx: PROPAGATION_REQUIRED の1トランザクション（READ COMMITTED）。例外ならロールバック</li>
 * </ul>
 */
@Component
public class JdbcStore implements Store {

    private final Queries queries;
    private final TransactionTemplate read;
    private final TransactionTemplate tx;

    public JdbcStore(JdbcClient jdbc, PlatformTransactionManager tm) {
        this.queries = new JdbcQueries(jdbc);
        this.read = new TransactionTemplate(tm);
        this.read.setPropagationBehavior(TransactionDefinition.PROPAGATION_SUPPORTS);
        this.tx = new TransactionTemplate(tm);
        this.tx.setPropagationBehavior(TransactionDefinition.PROPAGATION_REQUIRED);
    }

    @Override
    public <T> T read(Function<Queries, T> fn) {
        return read.execute(s -> fn.apply(queries));
    }

    @Override
    public <T> T tx(Function<Queries, T> fn) {
        return tx.execute(s -> fn.apply(queries));
    }
}
