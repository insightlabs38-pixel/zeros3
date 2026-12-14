#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3077/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3077/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3077/src/;done
test ! -L ma3077/src/zeros3.go
test "$(cat ma3072/run.exit)" = 0
python3 ma3069/apply.py ma3062/src/zeros3.go ma3077/tmp/base.go
python3 ma3077/generate.py ma3077/tmp/base.go ma3077/src/zeros3.go
cp ma3069/view_test.go ma3077/src/audit_view_test.go
cp ma3077/burst_test.go ma3077/src/audit_burst_test.go
gofmt -w ma3077/src/{zeros3,audit_view_test,audit_burst_test}.go
cd ma3077/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_view_test.go audit_burst_test.go);$GOMAXPROCS"
run_phase timing ../raw/timing.log env MA3077_TIMING=1 go test -short -v -run '^TestMA3077ColdBursts$' -timeout=850s -count=1
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA3077ColdBursts$' -timeout=960s -count=1
grep -q 'MA3077 exact cold signed pages=756' ../raw/timing.log
grep -q 'MA3077 exact cold signed pages=126' ../raw/race.log
test "$(grep -c MA3077_PAIR ../raw/timing.log)" = 108
printf '0\n' >../run.exit
