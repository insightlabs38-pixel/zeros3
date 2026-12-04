#!/usr/bin/env bash
set -euo pipefail
go=$1; scratch=$2
here=$(cd "$(dirname "$0")" && pwd)
export GOMAXPROCS=4 LR6_CORPUS="$scratch/corpus"
(
 cd "$scratch/engine"
 cp "$here/lr6_ranges_test.go" "$here/lr6_followup_test.go" .
 "$go" test -c -o "$scratch/lr6-followup.test" zeros3.go lr6_ranges_test.go lr6_followup_test.go
 "$scratch/lr6-followup.test" -test.timeout=5m -test.v -test.run '^TestLR6Diagnostic$'
) > "$scratch/raw/followup.log" 2>&1
