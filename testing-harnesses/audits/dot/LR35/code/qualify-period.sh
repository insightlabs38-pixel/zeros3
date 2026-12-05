#!/bin/bash
set -euo pipefail
repo=${1:?repo}
bash code/native.sh "$repo" period paged-period
for mode in period paged-period;do
 (
  cd "variants/$mode"
  go test -race -count=1 -timeout 6m -run '^TestLR35(ExactAnchors|PagedBudget|PeriodGate)$'
  go build -trimpath -o "../../tmp/lr35-$mode-engine" zeros3.go
  sha256sum zeros3.go "../../tmp/lr35-$mode-engine"
 ) >"raw/$mode-qualify.txt" 2>&1
done
