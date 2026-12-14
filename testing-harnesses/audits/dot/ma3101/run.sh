#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3101/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3101/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3101/src/;done
test ! -L ma3101/src/zeros3.go
test "$(cat ma3089/run.exit)" = 0
python3 ma3085/generate.py ma3062/src/zeros3.go ma3101/tmp/baseline.go
python3 ma3089/generate.py ma3101/tmp/baseline.go ma3101/tmp/lean.go ma3101/tmp/lean_test.go
python3 ma3101/generate.py ma3101/tmp/lean.go ma3101/src/zeros3.go ma3101/tmp/lean_test.go ma3101/src/audit_history_test.go
gofmt -w ma3101/src/{zeros3,audit_history_test}.go
cd ma3101/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_history_test.go);$GOMAXPROCS"
run_phase timing ../raw/timing.log go test -short -v -run '^TestMA3101MixedHistory$' -timeout=850s -count=1
grep -q 'MA3101 exact durable/reopen group members=46250' ../raw/timing.log
test "$(grep -c MA3101_PAIR ../raw/timing.log)" = 100
printf '0\n' >../run.exit
