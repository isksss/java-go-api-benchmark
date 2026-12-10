#!/usr/bin/env bash
# ローカルでの負荷試験（docs/08 の手順をローカル向けに縮めたもの）。
# 実装ごとに: DB をテンプレートから作り直す → 実装を起動 → ウォームアップ → シナリオ → 整合性チェック → 停止。
#
#   scripts/loadtest.sh S2 std-sqlc j-jdbc ...   （実装を省略すると8実装すべて）
#
# シナリオ:
#   S0  スモーク: 混合負荷を START_RATE で STAGE_SECS 秒（段階増加しない）
#   S2  混合負荷の処理能力: START_RATE から 10% ずつ上げ、SLO を満たした最後のレートを Rmax とする
#   S1:<API>  API 単体の処理能力（例 S1:A04）
#
# 環境変数（既定値はローカル向け。docs/08 の本番手順は STAGE_SECS=180 STAGE_WARMUP=30 WARMUP_SECS=300）
#   START_RATE=200  STAGE_SECS=60  STAGE_WARMUP=15  WARMUP_SECS=60  MAX_STAGES=40
#   TEMPLATE_DB=swms_template（scripts/large-db.sh で作る）
# 結果は results/<日付>_local-<シナリオ>/<実装>/ に置く。
set -euo pipefail
cd "$(dirname "$0")/.."

scenario=${1:?usage: $0 <S0|S2|S1:API> [実装...]}
shift
impls=("$@")
[ ${#impls[@]} -eq 0 ] && impls=(std-sqlc gin-sqlc echo-sqlc std-gorm gin-gorm echo-gorm j-jdbc j-jpa)

START_RATE=${START_RATE:-200}
STAGE_SECS=${STAGE_SECS:-60}
STAGE_WARMUP=${STAGE_WARMUP:-15}
WARMUP_SECS=${WARMUP_SECS:-60}
MAX_STAGES=${MAX_STAGES:-40}
TEMPLATE_DB=${TEMPLATE_DB:-swms_template}
APP_PORT=18080 # mise の環境が PORT=8080 を入れるので別名にする
BASE_URL=http://localhost:$APP_PORT
results=$PWD/results/$(date +%F)_local-${scenario/:/-}
mkdir -p "$results"

container=$(docker ps -q --filter name=postgres --filter name=java-go-api-benchmark)
psql() { docker exec -i -e PGOPTIONS="-c statement_timeout=0 -c lock_timeout=0" "$container" psql -X -q -v ON_ERROR_STOP=1 -U swms "$@"; }

case $scenario in
  S0 | S2) mode=mixed api= ;;
  S1:*) mode=single api=${scenario#S1:} ;;
  *) echo "シナリオが不正: $scenario" >&2; exit 2 ;;
esac

reset_db() {
  psql -d postgres -c "DROP DATABASE IF EXISTS swms WITH (FORCE)" -c "CREATE DATABASE swms TEMPLATE $TEMPLATE_DB"
  # 全テーブル・インデックスをメモリに載せ、統計をリセットする
  psql -d swms -c "SET statement_timeout = 0" \
    -c "SELECT count(pg_prewarm(c.oid)) FROM pg_class c JOIN pg_namespace n ON n.oid = c.relnamespace WHERE n.nspname = 'public' AND c.relkind IN ('r', 'i')" \
    -c "SELECT pg_stat_statements_reset(), pg_stat_reset()" >/dev/null
}

start_impl() { # $1 実装, $2 ログ
  case $1 in
    j-*) PORT=$APP_PORT java -XX:MaxRAMPercentage=75 -jar "java/${1#j-}/build/libs/$1.jar" >"$2" 2>&1 & ;;
    *) PORT=$APP_PORT "go/bin/$1" >"$2" 2>&1 & ;;
  esac
  echo $!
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

# 段階の判定と要約（1行、最後に OK / NG）。SLO（docs/08）: 全体 p99 ≤ 200ms、
# エラー率 < 0.1%（dropped_iterations もエラーに数える）、API ごとに p99 ≤ 500ms（A01 は 1,000ms）
stage_line() { python3 load/stage.py "$1" "$2" "$3"; } # $1 結果, $2 レート, $3 集計する秒数

eval "$(mise env -s bash)"
(cd go && go build -o bin/ ./cmd/...)
(cd java && ./gradlew -q bootJar)

for impl in "${impls[@]}"; do
  out=$results/$impl
  rm -rf "$out"
  mkdir -p "$out"
  echo "== $impl"
  update_offset=0 allocate_offset=0 created_orders=0 created_plans=0
  reset_db

  t0=$(python3 -c 'import time; print(time.time())')
  pid=$(start_impl "$impl" "$out/app.log")
  until curl -sf $BASE_URL/health/db >/dev/null; do
    kill -0 "$pid" 2>/dev/null || { echo "起動に失敗しました: $out/app.log"; exit 1; }
    sleep 0.05
  done
  python3 -c "import time; print(f'起動時間 {time.time() - $t0:.2f} 秒')" | tee "$out/startup.txt"
  echo "ts,rss_kb,cpu_pct" >"$out/resources.csv"
  (while kill -0 "$pid" 2>/dev/null; do
    echo "$(date +%s),$(ps -o rss=,%cpu= -p "$pid" | awk '{print $1","$2}')" >>"$out/resources.csv"; sleep 5
  done) &
  sampler=$!
  disown "$sampler" 2>/dev/null || true

  echo "ウォームアップ $(( START_RATE * 3 / 10 )) req/s × ${WARMUP_SECS}秒"
  mode_saved=$mode api_saved=$api
  mode=mixed api=
  run_k6 $(( START_RATE * 3 / 10 )) "$WARMUP_SECS" "$WARMUP_SECS" "$out/warmup.json" || true
  mode=$mode_saved api=$api_saved

  rate=$START_RATE rmax=0
  for n in $(seq 1 "$MAX_STAGES"); do
    f=$out/stage-$(printf '%02d' "$n")-$rate.json
    run_k6 "$rate" "$STAGE_SECS" "$STAGE_WARMUP" "$f" || true
    line=$(stage_line "$f" "$rate" $((STAGE_SECS - STAGE_WARMUP)))
    echo "$line" | tee -a "$out/stages.txt"
    ok=${line##* }
    [ "$ok" = OK ] && rmax=$rate
    [ "$scenario" = S0 ] && break
    [ $ok = NG ] && break
    rate=$(( (rate * 11 + 9) / 10 ))
  done
  echo "Rmax $rmax" | tee "$out/rmax.txt"

  kill "$pid"; wait "$pid" 2>/dev/null || true
  kill "$sampler" 2>/dev/null || true
  wait "$sampler" 2>/dev/null || true
  grep -c '"level":"ERROR"\|ERROR' "$out/app.log" >"$out/app-errors.txt" || true

  psql -d swms <load/verify.sql | tee "$out/verify.txt"
  echo "k6 の登録成功: 出荷指示 $created_orders 件、入荷予定 $created_plans 件" | tee -a "$out/verify.txt"
done

# 実装ごとの要約
{
  echo "| 実装 | Rmax (req/s) | 起動時間 | RSS 最大 (MB) | 整合性 |"
  echo "| --- | ---: | ---: | ---: | --- |"
  for impl in "${impls[@]}"; do
    out=$results/$impl
    [ -f "$out/rmax.txt" ] || continue
    rss=$(awk -F, 'NR>1 && $2>m {m=$2} END {printf "%.0f", m/1024}' "$out/resources.csv")
    ng=$(awk -F'|' '/^ *[1-5] /{s+=$2} END {print s+0}' "$out/verify.txt")
    echo "| $impl | $(awk '{print $2}' "$out/rmax.txt") | $(awk '{print $2}' "$out/startup.txt") 秒 | $rss | NG $ng 件 |"
  done
} | tee "$results/summary.md"
