#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3086/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3086/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3086/src/;done
test ! -L ma3086/src/zeros3.go
test "$(cat ma3081/run.exit)" = 0
python3 ma3081/generate.py ma3062/src/zeros3.go ma3086/src/zeros3.go
cp ma3086/live_test.go ma3086/src/audit_live_test.go
gofmt -w ma3086/src/{zeros3,audit_live_test}.go
cd ma3086/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_live_test.go);$GOMAXPROCS"
run_phase timing ../raw/timing.log go test -short -v -run '^TestMA3086FreshBatches$' -timeout=850s -count=1
test "$(grep -c 'MA3086 exact signed real batches=60' ../raw/timing.log)" = 2
test "$(grep -c MA3086_PAIR ../raw/timing.log)" = 40
printf '0\n' >../run.exit
