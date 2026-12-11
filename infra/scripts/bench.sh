#!/usr/bin/env bash
# AWS の負荷生成VMで実行する計測（docs/08「1回の計測の手順」「繰り返しと順番」）。
# 実装ごとに: DB をテンプレートから作り直し PostgreSQL を再起動 → APIサーバーVMでコンテナを起動
#   → ウォームアップ → シナリオ → 計測データの回収 → 整合性チェック → コンテナ停止。
#
#   infra/scripts/bench.sh S2 [実装...]        （実装を省略すると8実装すべて）
#   RUNS=1 infra/scripts/bench.sh S0 std-sqlc  （スモーク）
#
# シナリオ: S0（固定レート）、S2（10% ずつ上げて Rmax を求める）、S1:<API>（API 単体）
# 環境変数（既定値は docs/08 の値）:
#   RUNS=3  START_RATE=500  STAGE_SECS=180  STAGE_WARMUP=30  WARMUP_SECS=300  MAX_STAGES=40
#   TEMPLATE_DB=swms_template（infra/scripts/prepare-data.sh で作る）
# 結果は results/<日付>_aws-<シナリオ>/run-<回>/<実装>/ と results/<日付>_aws-<シナリオ>/summary.md。
set -euo pipefail
cd "$(dirname "$0")/../.."
set -a; . /etc/swms.env; set +a
export PGHOST=$DB_HOST PGPORT=$DB_PORT PGUSER=$DB_USER PGPASSWORD=$DB_PASSWORD

scenario=${1:?usage: $0 <S0|S2|S1:API> [実装...]}
shift
impls=("$@")
[ ${#impls[@]} -eq 0 ] && impls=(std-sqlc gin-sqlc echo-sqlc std-gorm gin-gorm echo-gorm j-jdbc j-jpa)

RUNS=${RUNS:-3}
START_RATE=${START_RATE:-500}
STAGE_SECS=${STAGE_SECS:-180}
STAGE_WARMUP=${STAGE_WARMUP:-30}
WARMUP_SECS=${WARMUP_SECS:-300}
MAX_STAGES=${MAX_STAGES:-40}
TEMPLATE_DB=${TEMPLATE_DB:-swms_template}
BASE_URL=http://api:8080
results=$PWD/results/$(date -u +%F)_aws-${scenario/:/-}
mkdir -p "$results"

psql() { PGOPTIONS="-c statement_timeout=0 -c lock_timeout=0" command psql -X -q -v ON_ERROR_STOP=1 "$@"; }

case $scenario in
  S0 | S2) mode=mixed api= ;;
  S1:*) mode=single api=${scenario#S1:} ;;
  *) echo "シナリオが不正: $scenario" >&2; exit 2 ;;
esac

# ---- 環境の記録（バージョン、インスタンス、VM間の帯域と遅延） ----
record_env() {
  imds() { # $1 ホスト（空ならこのVM）, $2 パス
    local cmd='t=$(curl -sX PUT http://169.254.169.254/latest/api/token -H "X-aws-ec2-metadata-token-ttl-seconds: 60"); curl -s -H "X-aws-ec2-metadata-token: $t" http://169.254.169.254/latest/meta-data/'"$2"
    if [ -z "$1" ]; then bash -c "$cmd"; else ssh "$1" "$cmd"; fi
  }
  {
    echo "date: $(date -u +%FT%TZ)"
    echo "repo: $(git rev-parse HEAD)"
    echo "loadgen: $(imds '' instance-type) $(imds '' placement/availability-zone)"
    echo "api: $(imds api instance-type)"
    echo "db: $(imds db instance-type)"
    echo "os: $(. /etc/os-release; echo "$PRETTY_NAME") $(uname -r)"
    echo "k6: $(k6 version | head -1)"
    echo "postgres: $(psql -d swms -Atc 'SHOW server_version')"
    echo "images:"
    ssh api "docker images --format '  {{.Repository}} {{.ID}} {{.Size}}' | grep swms- | sort"
    echo "settings: RUNS=$RUNS START_RATE=$START_RATE STAGE_SECS=$STAGE_SECS STAGE_WARMUP=$STAGE_WARMUP WARMUP_SECS=$WARMUP_SECS"
  } >"$results/env.txt"
  {
    for h in api db; do
      echo "== $h"
      ping -c 20 -q "$h" | tail -2
      ssh "$h" 'pkill iperf3; iperf3 -s -D -1'
      sleep 1
      iperf3 -c "$h" -t 10 -P 4 | tail -4
    done
  } >"$results/network.txt"
  cat "$results/env.txt" "$results/network.txt"
}

reset_db() {
  psql -d postgres -c "DROP DATABASE IF EXISTS swms WITH (FORCE)" -c "CREATE DATABASE swms TEMPLATE $TEMPLATE_DB"
  ssh db 'docker restart postgres >/dev/null && until docker exec postgres pg_isready -q -U swms; do sleep 1; done'
  psql -d swms \
    -c "SELECT count(pg_prewarm(c.oid)) FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace WHERE n.nspname = 'public' AND c.relkind IN ('r', 'i')" \
    -c "SELECT pg_stat_statements_reset(), pg_stat_reset()" >/dev/null
}

start_impl() { # $1 実装
  local opts
  case $1 in
    j-*) opts="-e 'JAVA_TOOL_OPTIONS=-Xlog:gc*:file=/logs/gc.log:time,uptime' -v /var/log/swms/$1:/logs" ;;
    *) opts="-e GODEBUG=gctrace=1" ;; # GC のログは標準エラー（docker logs）に出る
  esac
  ssh api "docker rm -f app >/dev/null 2>&1; rm -rf /var/log/swms/$1; mkdir -p /var/log/swms/$1 && chmod 777 /var/log/swms/$1
    docker run -d --name app --network host --ulimit nofile=65535:65535 --env-file /etc/swms.env $opts swms-$1 >/dev/null"
}

stop_impl() { # $1 実装, $2 出力先
  ssh api "docker logs app" >"$2/app.log" 2>&1 || true
  ssh api "docker rm -f app >/dev/null; cat /var/log/swms/$1/gc.log 2>/dev/null" >"$2/gc.log" || true
  [ -s "$2/gc.log" ] || rm -f "$2/gc.log"
  grep -c 'ERROR' "$2/app.log" >"$2/app-errors.txt" || true
}

# 5秒ごとに コンテナの CPU・メモリと、DB の接続状態を記録する（$1 出力先）
start_sampler() {
  echo "ts,cpu_pct,mem_usage" >"$1/resources.csv"
  echo "ts,state,wait_event_type,count" >"$1/pg_activity.csv"
  touch "$1/.sampling"
  (while [ -e "$1/.sampling" ]; do
    echo "$(date +%s),$(ssh api "docker stats --no-stream --format '{{.CPUPerc}},{{.MemUsage}}' app" 2>/dev/null)" >>"$1/resources.csv"
    psql -d swms -At -F, -c "SELECT extract(epoch FROM now())::int, coalesce(state, '-'), coalesce(wait_event_type, '-'), count(*)
      FROM pg_stat_activity WHERE datname = 'swms' GROUP BY 2, 3" >>"$1/pg_activity.csv" 2>/dev/null || true
    sleep 5
  done) &
}

# 直近 $1 秒の各VMの CPU 使用率（Prometheus / node_exporter）
cpu_line() {
  curl -s localhost:9090/api/v1/query --data-urlencode \
    "query=100 - avg by (instance) (rate(node_cpu_seconds_total{mode=\"idle\"}[${1}s])) * 100" |
    python3 -c '
import json, sys
r = {x["metric"]["instance"].split(":")[0]: float(x["value"][1]) for x in json.load(sys.stdin)["data"]["result"]}
l, a, d = (r.get(h, float("nan")) for h in ("loadgen", "api", "db"))
flags = (["負荷生成CPU超過で無効"] if l > 60 else []) + (["DB律速"] if d > 70 else [])
print(f"CPU loadgen {l:4.1f}% api {a:4.1f}% db {d:4.1f}%" + "".join(f" [{x}]" for x in flags))'
}

# k6 を1回流す。$1 レート, $2 秒, $3 集計から外す秒, $4 結果ファイル。SLO を満たせば 0
run_k6() {
  local rc=0
  (cd load && k6 run --quiet --no-color \
    -e BASE_URL=$BASE_URL -e MODE=$mode -e API="$api" -e RATE="$1" -e DURATION="$2" -e WARMUP="$3" \
    -e RUN_ID="$(printf '%06d' $((RANDOM * 30 + RANDOM % 30)))" \
    -e UPDATE_OFFSET="$update_offset" -e ALLOCATE_OFFSET="$allocate_offset" -e SUMMARY="$4" \
    wms.js >"${4%.json}.log" 2>&1) || rc=$?
  # A07・A18 の使った行を進める（DB を作り直すまで同じ行を使わない）
  read -r a07 a18 orders plans < <(python3 - "$4" <<'EOF'
import json, sys
m = json.load(open(sys.argv[1]))["metrics"]
c = lambda k: int(m.get(k, {}).get("values", {}).get("count", 0))
print(c("iterations{scenario:a07}"), c("iterations{scenario:a18}"), c("swms_created_orders"), c("swms_created_plans"))
EOF
)
  update_offset=$((update_offset + a07))
  allocate_offset=$((allocate_offset + a18))
  created_orders=$((created_orders + orders))
  created_plans=$((created_plans + plans))
  return $rc
}

measure() { # $1 実装, $2 出力先
  local impl=$1 out=$2
  rm -rf "$out"
  mkdir -p "$out"
  update_offset=0 allocate_offset=0 created_orders=0 created_plans=0
  reset_db

  t0=$(date +%s.%N)
  start_impl "$impl"
  until curl -sf $BASE_URL/health/db >/dev/null; do
    ssh api 'docker inspect -f "{{.State.Running}}" app' | grep -q true || { stop_impl "$impl" "$out"; echo "起動に失敗しました: $out/app.log"; return 1; }
    sleep 0.05
  done
  python3 -c "print(f'起動時間 {$(date +%s.%N) - $t0:.2f} 秒')" | tee "$out/startup.txt"
  start_sampler "$out"

  if [ "$scenario" != S5 ]; then
    echo "ウォームアップ $((START_RATE * 3 / 10)) req/s × ${WARMUP_SECS}秒"
    local mode_saved=$mode api_saved=$api
    mode=mixed api=
    run_k6 $((START_RATE * 3 / 10)) "$WARMUP_SECS" "$WARMUP_SECS" "$out/warmup.json" || true
    mode=$mode_saved api=$api_saved
  fi

  local rate=$START_RATE rmax=0 n line ok
  for n in $(seq 1 "$MAX_STAGES"); do
    f=$out/stage-$(printf '%02d' "$n")-$rate.json
    run_k6 "$rate" "$STAGE_SECS" "$STAGE_WARMUP" "$f" || true
    line=$(python3 load/stage.py "$f" "$rate" $((STAGE_SECS - STAGE_WARMUP)))
    ok=${line##* }
    echo "${line% *}  $(cpu_line $((STAGE_SECS - STAGE_WARMUP)))  $ok" | tee -a "$out/stages.txt"
    [ "$ok" = OK ] && rmax=$rate
    [ "$scenario" = S0 ] && break
    [ "$ok" = NG ] && break
    rate=$(((rate * 11 + 9) / 10))
  done
  echo "Rmax $rmax" | tee "$out/rmax.txt"

  rm -f "$out/.sampling"
  wait
  stop_impl "$impl" "$out"

  psql -d swms -c "SELECT calls, round(total_exec_time::numeric, 1) AS total_ms, round(mean_exec_time::numeric, 3) AS mean_ms, rows, left(regexp_replace(query, '\s+', ' ', 'g'), 120) AS query
    FROM pg_stat_statements ORDER BY total_exec_time DESC LIMIT 40" >"$out/pg_stat_statements.txt"
  psql -d swms -c "SELECT xact_commit, xact_rollback, deadlocks, conflicts, blks_read, blks_hit FROM pg_stat_database WHERE datname = 'swms'" >"$out/pg_stat_database.txt"
  psql -d swms <load/verify.sql | tee "$out/verify.txt"
  echo "k6 の登録成功: 出荷指示 $created_orders 件、入荷予定 $created_plans 件" | tee -a "$out/verify.txt"
}

record_env
for r in $(seq 1 "$RUNS"); do
  # 回ごとに実装の順番をずらす（docs/08「繰り返しと順番」）
  order=("${impls[@]:$(((r - 1) % ${#impls[@]}))}" "${impls[@]:0:$(((r - 1) % ${#impls[@]}))}")
  for impl in "${order[@]}"; do
    echo "== run $r / $RUNS: $impl"
    measure "$impl" "$results/run-$r/$impl" || true
  done
done

# 実装ごとの要約（3回の中央値と変動係数）
python3 - "$results" "${impls[@]}" <<'EOF' | tee "$results/summary.md"
import glob, os, re, statistics as st, sys
root, impls = sys.argv[1], sys.argv[2:]
def read(path, pat):
    try:
        m = re.search(pat, open(path).read())
        return float(m.group(1)) if m else None
    except FileNotFoundError:
        return None
def mem_mb(s):
    m = re.match(r"([\d.]+)\s*([KMG]i?B)", s.strip())
    if not m: return 0
    return float(m.group(1)) * {"KiB": 1/1024, "KB": 1/1000, "MiB": 1, "MB": 1, "GiB": 1024, "GB": 1000}[m.group(2)]
print("| 実装 | Rmax 中央値 (req/s) | 変動係数 | 起動時間 中央値 | メモリ最大 中央値 (MB) | 整合性NG | 回数 |")
print("| --- | ---: | ---: | ---: | ---: | ---: | ---: |")
for impl in impls:
    dirs = sorted(glob.glob(f"{root}/run-*/{impl}"))
    rmax = [v for d in dirs if (v := read(f"{d}/rmax.txt", r"Rmax (\d+)")) is not None]
    start = [v for d in dirs if (v := read(f"{d}/startup.txt", r"([\d.]+) 秒")) is not None]
    mem = []
    for d in dirs:
        rows = [l.split(",", 2) for l in open(f"{d}/resources.csv").read().splitlines()[1:]] if os.path.exists(f"{d}/resources.csv") else []
        mem.append(max([mem_mb(r[2].split("/")[0]) for r in rows if len(r) == 3] or [0]))
    ng = 0
    for d in dirs:
        if os.path.exists(f"{d}/verify.txt"):
            ng += sum(int(l.split("|")[1]) for l in open(f"{d}/verify.txt") if re.match(r"^\s*[1-5] ", l))
    cv = f"{st.pstdev(rmax) / st.mean(rmax) * 100:.1f}%" if len(rmax) > 1 and st.mean(rmax) else "-"
    f = lambda xs, fmt: fmt.format(st.median(xs)) if xs else "-"
    print(f"| {impl} | {f(rmax, '{:.0f}')} | {cv} | {f(start, '{:.2f} 秒')} | {f(mem, '{:.0f}')} | {ng} | {len(rmax)} |")
EOF
