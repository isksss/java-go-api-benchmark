#!/usr/bin/env bash
# AWS の負荷生成VMで実行する。large データを DB VM に作り、計測用のテンプレート DB（swms_template）にする。
#   infra/scripts/prepare-data.sh [scale]   （既定 1 = docs/07 の large）
# パラメーターファイルは data/params/ にできる（k6 が読む）。
set -euo pipefail
cd "$(dirname "$0")/../.."
set -a; . /etc/swms.env; set +a
export PGHOST=$DB_HOST PGPORT=$DB_PORT PGUSER=$DB_USER PGPASSWORD=$DB_PASSWORD
export PGOPTIONS="-c statement_timeout=0 -c lock_timeout=0"
scale=${1:-1}

(cd datagen && go run . -scale "$scale" -db swms_large -params ../data/params)
psql -X -q -v ON_ERROR_STOP=1 -d postgres \
  -c "DROP DATABASE IF EXISTS swms_template WITH (FORCE)" \
  -c "ALTER DATABASE swms_large RENAME TO swms_template"
psql -X -d postgres -c "SELECT pg_size_pretty(pg_database_size('swms_template')) AS swms_template"
ls -l data/params
