/**
 * docs/02_データモデル.md のテーブルと1対1のエンティティ（docs/06 の ORM版のルール）。
 *
 * <ul>
 * <li>主キーは IDENTITY（{@code GenerationType.IDENTITY}）</li>
 * <li>関連は {@code @ManyToOne(fetch = LAZY)} だけ。必要なところで JOIN FETCH する（N+1 を避ける）</li>
 * <li>version は仕様の {@code version = version + 1} を手で書く（{@code @Version} の楽観ロックは使わない）</li>
 * <li>created_at・updated_at はリクエスト受付時刻を明示的に入れる（Hibernate の自動設定は使わない）</li>
 * </ul>
 */
package io.github.isksss.swms.jpa.entity;
