#!/usr/bin/env bash
set -euo pipefail
p="$d/ma121/tmp"
export GOMAXPROCS=1 GOGC=100
source "$p/code/inputs121.sh"
export MA116_INPUTS="$MA121_BENCH" MA100_MANAGED="$MA121_BENCH:$d/lr70/tmp/inputs/Google.Protobuf-3.29.3.dll:$d/lr70/tmp/inputs/Mono.Cecil-0.11.6.dll"
for f in ${MA100_MANAGED//:/ }; do test -f "$f"; done
for _ in $(seq 1 360); do test -x "$p/count_scratch-race.test" && break; sleep 1; done
taskset -c 7 "$p/count_scratch-race.test" -test.v -test.run '^Test(MA121(Parser|Real|BudgetParity|ConflictingKindParity)|MA100NativeManaged)$' > "$p/logs/count_scratch-race.log" 2>&1
