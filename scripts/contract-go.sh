#!/usr/bin/env bash
# Go の各実装を順に起動して契約テストを流す。引数で実装を絞れる（例: std-sqlc gin-gorm）。
# mise の環境（DB_* / JWT_SECRET）で動かす: mise run test:contract:go
set -euo pipefail
cd "$(dirname "$0")/.."
(cd go && go build -o bin/ ./cmd/...)
targets=("$@")
[ ${#targets[@]} -eq 0 ] && targets=($(ls go/bin))
port=18080
fail=0
for t in "${targets[@]}"; do
  log=$(mktemp)
  PORT=$port go/bin/$t >"$log" 2>&1 &
  pid=$!
  for _ in $(seq 50); do curl -sf "http://localhost:$port/health" >/dev/null && break; sleep 0.1; done
  if (cd contract-test && BASE_URL=http://localhost:$port go test -count=1 ./... >"$log.test" 2>&1); then
    echo "PASS $t"
  else
    echo "FAIL $t"; tail -40 "$log.test"; fail=1
  fi
  kill $pid; wait $pid 2>/dev/null || true
  if grep -q '"level":"ERROR"' "$log"; then echo "  ($t がエラーログを出しました: $log)"; fi
done
exit $fail
