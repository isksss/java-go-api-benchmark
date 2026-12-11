# 計測環境（AWS）

[docs/08](../docs/08_性能比較検証方法.md) の「環境」を Terraform で作り、負荷生成VMから計測を流す。

```mermaid
flowchart LR
  L[loadgen 10.42.1.10<br>c7i.4xlarge<br>k6・datagen・Prometheus] -- HTTP --> A[api 10.42.1.20<br>c7i.xlarge<br>Docker で実装1つ]
  A -- PostgreSQL --> D[(db 10.42.1.30<br>r7i.4xlarge + gp3 16,000 IOPS<br>PostgreSQL 18.7)]
  L -- ssh --> A & D
```

- 3台は同じAZのクラスタープレイスメントグループに置く。AZ は3種類のインスタンスをすべて出せるところを自動で選ぶ
- OS は Ubuntu 26.04 LTS（Canonical 公式 AMI）。`somaxconn`・`ip_local_port_range`・`nofile` は docs/08 の値
- 外から入れるのは SSH（`allowed_ssh_cidrs`）だけ。3台の間はすべて許可
- 起動時に cloud-init がリポジトリを `/opt/swms` に clone し、役割ごとに準備する
  - db: PostgreSQL 18.7（公式イメージ、`--network host`、docs/08 の設定値）
  - api: Docker と8実装のイメージ（`swms-<実装>`）
  - loadgen: k6 v2.4.0、Go 1.27.5（datagen 用）、psql、Prometheus（3台の node_exporter を5秒ごとに集める）
- DB のパスワードと JWT の秘密鍵は Terraform が乱数で作り、各VMの `/etc/swms.env` に置く

## 費用の目安

東京リージョンのオンデマンドで **1時間あたり約2.5ドル**（3台＋gp3 の追加 IOPS・スループット）。
S2 を8実装×3回流すと、1実装あたり 40〜60 分として 16〜24 時間かかる。**使い終わったらすぐ `terraform destroy` する。**

## 使い方

### 1. 作る

```bash
cd infra/terraform
terraform init
terraform apply -var 'allowed_ssh_cidrs=["<自分のIP>/32"]'
```

主な変数（`variables.tf`）:

| 変数 | 既定値 | 備考 |
| --- | --- | --- |
| `region` | `ap-northeast-1` | |
| `allowed_ssh_cidrs` | なし（必須） | |
| `ssh_public_key_path` | `~/.ssh/id_ed25519.pub` | |
| `api_instance_type` | `c7i.xlarge` | S8 では `c7i.large` / `c7i.2xlarge` |
| `repo_ref` | `main` | 計測するコミット。push 済みであること |

準備には 15〜20 分かかる（api の Java イメージのビルドが長い）。終わったかは各VMで確かめる。

```bash
ssh ubuntu@<ip> 'cloud-init status --wait; ls /var/lib/swms-ready'
```

ログは各VMの `/var/log/swms-setup.log`。

### 2. データを作る（loadgen で、約10分）

```bash
ssh ubuntu@<loadgenのIP>
cd /opt/swms
infra/scripts/prepare-data.sh
```

db に `swms_template` ができ、loadgen に `data/params/` ができる。

### 3. 計測する（loadgen で）

長くかかるので `tmux` の中で流す。

```bash
tmux new -s bench
RUNS=1 START_RATE=200 STAGE_SECS=60 STAGE_WARMUP=15 WARMUP_SECS=60 infra/scripts/bench.sh S0 std-sqlc   # まずスモーク
infra/scripts/bench.sh S2                                                                                # 本番（docs/08 の値）
```

`bench.sh` は実装ごとに docs/08「1回の計測の手順」を流す。

1. `swms_template` から `swms` を作り直し、PostgreSQL を再起動して `pg_prewarm`・統計リセット
2. api でコンテナを起動（`docker run --network host`）し、`/health/db` が返るまでを起動時間とする
3. ウォームアップ（`0.3 × START_RATE` で `WARMUP_SECS` 秒）
4. シナリオ（S2 は `START_RATE` から 10% ずつ上げ、SLO を外したら止める）
5. 回収: k6 の JSON、コンテナのログ（Go の `gctrace`）、Java の `gc.log`、`docker stats`、`pg_stat_activity`、`pg_stat_statements`、`pg_stat_database`
6. 整合性チェック（`load/verify.sql` と k6 の登録件数）

`RUNS`（既定 3）回くり返し、回ごとに実装の順番をずらす。
段階ごとの行には Prometheus から取った3台の CPU 使用率が付き、
負荷生成VMが 60% を超えたら `[負荷生成CPU超過で無効]`、DB が 70% を超えたら `[DB律速]` と出る。

最初の `START_RATE`（既定 500）は、スモークの結果を見て Rmax の半分くらいに合わせる。

### 4. 結果を持ってくる

```bash
terraform output -raw fetch_results   # 表示された rsync をリポジトリのルートで実行
```

`results/<日付>_aws-<シナリオ>/` に `env.txt`（バージョン・インスタンス）、`network.txt`（iperf3・ping）、
`run-<回>/<実装>/`、`summary.md`（3回の中央値と変動係数）が入る。k6 の JSON とログはコミットしない（`.gitignore`）。

Prometheus の画面は `ssh -L 9090:localhost:9090 ubuntu@<loadgenのIP>` で <http://localhost:9090> を開く。

### 5. 消す

```bash
terraform destroy -var 'allowed_ssh_cidrs=["<自分のIP>/32"]'
```

## 注意

- Terraform の state に DB のパスワード・JWT の秘密鍵・VM間の SSH 秘密鍵が平文で入る。state は手元だけに置き、コミットしない
- `user_data` と AMI の変更では VM を作り直さない（`ignore_changes`）。作り直すときは `terraform apply -replace=...`
- クラスタープレイスメントグループは容量不足で起動に失敗することがある。そのときは時間をおくか `region` を変える
