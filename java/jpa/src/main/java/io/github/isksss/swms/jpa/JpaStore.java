package io.github.isksss.swms.jpa;

import java.util.function.Function;

import org.springframework.orm.jpa.EntityManagerFactoryUtils;
import org.springframework.orm.jpa.EntityManagerHolder;
import org.springframework.stereotype.Component;
import org.springframework.transaction.PlatformTransactionManager;
import org.springframework.transaction.TransactionDefinition;
import org.springframework.transaction.support.TransactionSynchronizationManager;
import org.springframework.transaction.support.TransactionTemplate;

import io.github.isksss.swms.service.Queries;
import io.github.isksss.swms.service.Store;
import jakarta.persistence.EntityManager;
import jakarta.persistence.EntityManagerFactory;

/**
 * Spring Data JPA（JpaTransactionManager）を使う Store（ORM版）。
 *
 * <ul>
 * <li>read: トランザクションを張らない（自動コミット）。EntityManager を1つ開いてスレッドに結び付け、fn の間はそれを使う
 * （Spring の OpenEntityManagerInView と同じ仕組み）。Spring の既定では EntityManager は最初に使ったときに取った接続を
 * 閉じるまで持つので、接続は1本だけ使う。書き込む A06・A07 は {@link JpaQueries} の insertItem・updateItem が
 * トランザクションを張るが、結び付けた EntityManager（同じ接続）の上で張るので2本目の接続は取らない</li>
 * <li>tx: PROPAGATION_REQUIRED の1トランザクション（READ COMMITTED）。例外ならロールバック。
 * コミット時のフラッシュで起きた DB のエラーも、原因に SQLException を含んだままここから投げられる
 * （service のやり直しの対象になる）</li>
 * </ul>
 */
@Component
public class JpaStore implements Store {

    private final Queries queries;
    private final EntityManagerFactory emf;
    private final TransactionTemplate tx;

    public JpaStore(JpaQueries queries, EntityManagerFactory emf, PlatformTransactionManager tm) {
        this.queries = queries;
        this.emf = emf;
        this.tx = new TransactionTemplate(tm);
        this.tx.setPropagationBehavior(TransactionDefinition.PROPAGATION_REQUIRED);
    }

    @Override
    public <T> T read(Function<Queries, T> fn) {
        EntityManager em = emf.createEntityManager();
        TransactionSynchronizationManager.bindResource(emf, new EntityManagerHolder(em));
        try {
            return fn.apply(queries);
        } finally {
            TransactionSynchronizationManager.unbindResource(emf);
            EntityManagerFactoryUtils.closeEntityManager(em);
        }
    }

    @Override
    public <T> T tx(Function<Queries, T> fn) {
        return tx.execute(s -> fn.apply(queries));
    }
}
