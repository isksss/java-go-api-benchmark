# S2（混合負荷の処理能力）ローカル実行 2026-12-10

**注意: 実装の比較には使えない数値。** k6・実装・PostgreSQL を同じマシン（Apple M6、12コア、32GB。Docker は 12CPU・16GB）で動かし、
1段階 45 秒（集計は後半 35 秒）、ウォームアップ 30 秒、各実装1回だけ流した。手順が通ることの確認が目的。

    START_RATE=500 STAGE_SECS=45 STAGE_WARMUP=10 WARMUP_SECS=30 scripts/loadtest.sh S2

- データ: docs/07 の large（datagen、seed 20261210）。実装ごとに swms_template から DB を作り直した。
- 全実装でアプリのログは 200 / 201 だけ（4xx・5xx なし）。SLO を外した原因は応答時間（多くは A15 の一括登録）と dropped_iterations。
- 整合性チェック（docs/08 の 1〜5）はすべて 0 件。k6 の登録成功件数と DB の増加件数も一致（verify.txt）。
- 多くの実装が 888 req/s で止まっているのは、同じマシン上の k6 と PostgreSQL も CPU を使うためと考えられる。

各実装のディレクトリ: stages.txt（段階ごとの結果）、verify.txt、startup.txt、resources.csv（5秒ごとの RSS・CPU）。
k6 の JSON とログは大きいのでコミットしていない。

| 実装 | Rmax (req/s) | 起動時間 | RSS 最大 (MB) | 整合性 |
| --- | ---: | ---: | ---: | --- |
| std-sqlc | 807 | 0.19 秒 | 47 | NG 0 件 |
| gin-sqlc | 605 | 0.43 秒 | 46 | NG 0 件 |
| echo-sqlc | 888 | 0.46 秒 | 47 | NG 0 件 |
| std-gorm | 888 | 0.73 秒 | 61 | NG 0 件 |
| gin-gorm | 888 | 0.54 秒 | 65 | NG 0 件 |
| echo-gorm | 888 | 0.75 秒 | 62 | NG 0 件 |
| j-jdbc | 888 | 1.13 秒 | 329 | NG 0 件 |
| j-jpa | 733 | 2.06 秒 | 489 | NG 0 件 |
