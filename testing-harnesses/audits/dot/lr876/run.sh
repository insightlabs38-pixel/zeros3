#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
test ! -f lr876/run.exit || exit 0
. ./run-tools/run_phase.sh
test "$(cat lr875/run.exit)" = 0
f="$r/lr873/tmp/layout-fixture"
test -d "$f/loose" && test -s "$f/all"
(cd "$f";sha256sum -c "$r/lr875/raw/fixture-receipt.sha256")
export GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOMEMLIMIT=800MiB
python3 lr876/generate.py lr875/read.go lr876/tmp/read.go
gofmt -w lr876/tmp/read.go
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr876/tmp/read.go lr875/raw/fixture-receipt.sha256);$GOMAXPROCS"
run_phase build lr876/raw/build.log go build -o lr876/tmp/read lr876/tmp/read.go
for setting in 100 off;do
 run_phase "gc-$setting" "lr876/raw/gc-$setting.log" env GOGC="$setting" lr876/tmp/read "$f"
 test "$(grep -c '^LR876_RESULT' "lr876/raw/gc-$setting.log")" = 36
 python3 run-tools/compare-heldout-pairs.py "lr876/raw/gc-$setting.log" --tag LR876_RESULT --counts 36 --metrics alloc,cpu_ns,elapsed_ns --proof exact,payload_bytes --arms 1,2 >"lr876/raw/paired-$setting.json"
done
printf '0\n' >lr876/run.exit
