#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3091/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3091/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3091/src/;done
test ! -L ma3091/src/zeros3.go
python3 ma3091/generate.py ma3062/src/zeros3.go ma3091/src/zeros3.go
cp ma3091/response_test.go ma3091/src/audit_response_test.go
gofmt -w ma3091/src/{zeros3,audit_response_test}.go
cd ma3091/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_response_test.go);$GOMAXPROCS"
run_phase timing ../raw/timing.log go test -short -v -run '^TestMA3091' -timeout=850s -count=1
grep -q 'MA3091 exact XML oracle=25' ../raw/timing.log
grep -q 'MA3091 exact signed XML=875' ../raw/timing.log
test "$(grep -c MA3091_PAIR ../raw/timing.log)" = 175
printf '0\n' >../run.exit
