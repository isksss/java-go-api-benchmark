#!/usr/bin/env bash
# 契約テストを流したときに実装が発行した SQL と回数（pg_stat_statements の calls）を出す。
# SQL共通版（J-JDBC と G-*-SQLC）の SQL の一致確認に使う（docs/06_実装バリエーションと実装ルール.md）。
#
#   scripts/sql-calls.sh <実装を起動するコマンド...> > 出力ファイル
#   例: scripts/sql-calls.sh go/bin/std-sqlc > /tmp/go.txt
#       scripts/sql-calls.sh java -jar java/jdbc/build/libs/j-jdbc.jar > /tmp/jdbc.txt
#       diff /tmp/go.txt /tmp/jdbc.txt
#
# - 実装は専用のロール（swms_sqlcalls、設定は swms と同じ）で DB に接続させ、そのロールの文だけを数える。
#   契約テスト自身（データの入れ直し、確認用の SELECT、ロックを取る文）は swms で動くので数えない
# - 文の比較のため、$n をすべて ? にして、コメントを消し、空白をまとめる。同じ文になったものは calls を合計する
#   （sqlc は同じ $n を2回以上使えるが、JDBC は ? ごとに別のパラメーターになるため番号が変わる。
#    パラメーターの型も違うことがあり、queryid は一致しない）
# - BEGIN / COMMIT / ROLLBACK は大文字にそろえる（pgx は小文字で送る）
# - 注意: PgJDBC は COMMIT / ROLLBACK を拡張プロトコル（名前付きの準備済み文）で送るため、
#   pg_stat_statements の calls が実際の回数より少なく出る。正確な回数は log_statement = 'all' のサーバーログで確かめる。
#   また PgJDBC は接続ごとに SET application_name、HikariCP は起動時に SHOW TRANSACTION ISOLATION LEVEL を1回発行する
# - 環境変数 CONTRACT_DIR で契約テストのディレクトリを変えられる（既定 contract-test）
# mise の環境（DB_* / JWT_SECRET）で動かす。実装は PORT=18080 で起動する。
set -euo pipefail
cd "$(dirname "$0")/.."
[ $# -ge 1 ] || { echo "usage: $0 <実装を起動するコマンド...>" >&2; exit 2; }

role=swms_sqlcalls
port=18080
contract_dir=${CONTRACT_DIR:-contract-test}
container=$(docker ps -q --filter name=postgres --filter name=java-go-api-benchmark)
psql() { docker exec -i "$container" psql -q -X -v ON_ERROR_STOP=1 -U "${DB_USER:-swms}" -d "${DB_NAME:-swms}" "$@"; }

# 計測用のロール（docs/03 の DB 側の設定を swms と同じにする）
psql >/dev/null <<SQL
DO \$\$ BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = '$role') THEN
    CREATE ROLE $role LOGIN PASSWORD '${DB_PASSWORD:-swms}';
  END IF;
END \$\$;
ALTER ROLE $role SET statement_timeout = '10s';
ALTER ROLE $role SET lock_timeout = '5s';
ALTER ROLE $role SET "TimeZone" = 'UTC';
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO $role;
GRANT USAGE, SELECT, UPDATE ON ALL SEQUENCES IN SCHEMA public TO $role;
SQL

# 起動時に発行する文も数えるため、起動の前にリセットする
psql -c "SELECT pg_stat_statements_reset()" >/dev/null
log=$(mktemp)
DB_USER=$role PORT=$port "$@" >"$log" 2>&1 &
pid=$!
trap 'kill $pid 2>/dev/null || true' EXIT
for _ in $(seq 150); do curl -sf "http://localhost:$port/health" >/dev/null && break; sleep 0.2; done
curl -sf "http://localhost:$port/health" >/dev/null || { echo "実装が起動しませんでした: $log" >&2; exit 1; }

if ! (cd "$contract_dir" && BASE_URL=http://localhost:$port go test -count=1 ./... >"$log.test" 2>&1); then
  echo "契約テストが失敗しました（SQL の回数はそのまま出します）: $log.test" >&2
  tail -20 "$log.test" >&2
fi
kill $pid; wait $pid 2>/dev/null || true
trap - EXIT

psql -At -F $'\t' <<SQL
WITH s AS (
  SELECT btrim(regexp_replace(regexp_replace(regexp_replace(query, '--[^\n]*', '', 'g'),
                                             '\\\$[0-9]+', '?', 'g'), '\s+', ' ', 'g'), ' ;') AS q,
         calls
  FROM pg_stat_statements s JOIN pg_roles r ON r.oid = s.userid
  WHERE r.rolname = '$role'
)
SELECT CASE WHEN lower(q) IN ('begin', 'commit', 'rollback') THEN upper(q) ELSE q END AS query, sum(calls) AS calls
FROM s GROUP BY 1 ORDER BY 1;
SQL
