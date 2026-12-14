#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 3600 9
test ! -f ma3076/run.exit || exit 0
. ./run-tools/run_phase.sh
python3 run-tools/cache-reclaim.py "$d/cache" --min-free 3200000000 --age-hours 1
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma3076/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false" ZEROS3_LOCATOR_RESIDENT=1048576 ZEROS3_PACK_WINDOWS=0
for f in "$r"/ma3062/src/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3076/src/;done
test ! -L ma3076/src/zeros3.go
test "$(cat ma3074/run.exit)" = 0
sha256sum -c lr847/archive.sha256
python3 ma3076/generate.py ma3062/src/zeros3.go ma3076/src/zeros3.go ma3076/src/audit_list_test.go
gofmt -w ma3076/src/{zeros3,audit_list_test}.go
cd ma3076/src
export MA3076_ARCHIVES="$r/lr735/fixture"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_list_test.go ../../lr847/archive.sha256);$GOMAXPROCS"
run_phase timing ../raw/timing.log env MA3076_TIMING=1 go test -short -v -run '^TestMA3076GroupedList$' -timeout=850s -count=1
grep -q 'MA3076 exact signed HTTP pages=' ../raw/timing.log
grep -q 'MA3076 exact point controls=' ../raw/timing.log
test "$(grep -c MA3076_PAIR ../raw/timing.log)" = 325
test "$(grep -c MA3076_POINT ../raw/timing.log)" = 50
printf '0\n' >../run.exit
