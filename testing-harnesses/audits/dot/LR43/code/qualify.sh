#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
export LR43_FIXTURES="$PWD/tmp/fixtures"
for v in stock fit stock-clip fit-clip; do
 cp code/lr43_sync_test.go "tmp/$v/"
 (cd "tmp/$v"; LR43_MODE=$v go test -race -run '^TestLR43FitTailAndConcurrent$' -v zeros3.go lr43_test.go lr43_sync_test.go)
done
