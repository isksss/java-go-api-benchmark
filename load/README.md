# 負荷試験（ローカル）

docs/07 の large データと docs/08 の手順を、1台のマシンで流せるようにしたもの。

1. データを作る（約5分。DB は約14GB）

   ```bash
   scripts/large-db.sh
   ```

   `swms_template`（計測のたびに `swms` をここから作り直す）と `data/large.dump`、`data/params/*.csv` ができる。
   ローカルの `swms` は作り直されるので、契約テストの前には `mise run db:reset` を流す。

2. 流す

   ```bash
   scripts/loadtest.sh S0 std-sqlc          # スモーク
   scripts/loadtest.sh S2                   # 8実装すべてで段階増加し Rmax を求める
   scripts/loadtest.sh S1:A08 j-jdbc        # API 単体
   ```

   結果は `results/<日付>_local-<シナリオ>/` に置く（段階ごとの k6 の JSON、stages.txt、verify.txt、summary.md）。

## docs/08 との違い

- 1段階 45〜60 秒（docs/08 は 3 分）、ウォームアップ 30〜60 秒（同 5 分）。`STAGE_SECS` などで docs/08 の値にできる。
- k6・実装・PostgreSQL が同じマシンで CPU を取り合う。数値は手順の確認用で、実装の比較には使えない。
- 実装はコンテナではなくプロセスで起動する。
- トークンは setup で1回だけ取る（50分を超える S4 は未対応）。
- A07 は商品を重複させない行を DB を作り直すまで1回ずつ使う（version は常に 0）。
