#!/usr/bin/env bash
# large データセットを作り、計測用のテンプレート DB（swms_template）とダンプ（data/large.dump）にする。
#   scripts/large-db.sh [scale]   （既定 1 = docs/07 の large）
# 計測のたびに scripts/loadtest.sh が swms_template から swms を作り直す（docs/08「1回の計測の手順」）。
# 注意: ローカルの swms（契約テスト用）も作り直されるので、契約テストの前に mise run db:reset を流す。
set -euo pipefail
cd "$(dirname "$0")/.."
scale=${1:-1}
container=$(docker ps -q --filter name=postgres --filter name=java-go-api-benchmark)
psql() { docker exec -i "$container" psql -X -q -v ON_ERROR_STOP=1 -U swms "$@"; }

(cd datagen && go run . -scale "$scale" -db swms_large -params ../data/params)
psql -d postgres -c "DROP DATABASE IF EXISTS swms_template WITH (FORCE)" -c "ALTER DATABASE swms_large RENAME TO swms_template"
mkdir -p data
docker exec "$container" pg_dump -U swms -Fc -Z 1 -f /tmp/large.dump swms_template
docker cp "$container:/tmp/large.dump" data/large.dump
docker exec "$container" rm /tmp/large.dump
ls -lh data/large.dump
