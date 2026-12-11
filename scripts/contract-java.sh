#!/usr/bin/env bash
# Java の各実装（java/*/build/libs/j-*.jar、例: j-jdbc.jar）を順に起動して契約テストを流す。引数で実装を絞れる（例: j-jdbc）。
# mise の環境（DB_* / JWT_SECRET / java）で動かす: mise run test:contract:java
set -euo pipefail
cd "$(dirname "$0")/.."
(cd java && ./gradlew -q bootJar)
targets=("$@")
if [ ${#targets[@]} -eq 0 ]; then
  for jar in java/*/build/libs/j-*.jar; do targets+=("$(basename "$jar" .jar)"); done
fi
port=18080
fail=0
for t in "${targets[@]}"; do
  jar=$(ls java/*/build/libs/"$t".jar)
  log=$(mktemp)
  PORT=$port java -XX:MaxRAMPercentage=75 -jar "$jar" >"$log" 2>&1 &
  pid=$!
  for _ in $(seq 150); do curl -sf "http://localhost:$port/health" >/dev/null && break; sleep 0.2; done
  if ! curl -sf "http://localhost:$port/health" >/dev/null; then
    echo "FAIL $t（起動しませんでした: $log）"; kill $pid 2>/dev/null || true; fail=1; continue
  fi
  if (cd contract-test && BASE_URL=http://localhost:$port go test -count=1 ./... >"$log.test" 2>&1); then
    echo "PASS $t"
  else
    echo "FAIL $t"; tail -40 "$log.test"; fail=1
  fi
  kill $pid; wait $pid 2>/dev/null || true
  if grep -q ' ERROR ' "$log"; then echo "  ($t がエラーログを出しました: $log)"; fi
done
exit $fail
