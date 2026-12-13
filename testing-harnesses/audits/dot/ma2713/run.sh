#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2713/run.exit || exit 0
test "$(cat ma2709/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2709/src"; source="$base/zeros3.go"
test "$(git hash-object "$source")" = "$(cat ma2709/raw/engine.blob)"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2713/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2713/src/;done
python3 ma2713/generate.py "$source" ma2713/src/zeros3.go ma2713/stock_run_test.go
gofmt -w ma2713/{read_ring_test.go,stock_run_test.go,src/zeros3.go}
cp ma2713/{read_ring_test.go,stock_run_test.go} ma2713/src/
(diff -u --label a/zeros3.go --label b/zeros3.go "$source" ma2713/src/zeros3.go || [[ $? == 1 ]]) >ma2713/bounded-unique-verification-read-results.patch
git hash-object ma2713/src/zeros3.go >ma2713/raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2713/src/{zeros3.go,read_ring_test.go,stock_run_test.go,zeros3_df87_test.go,zeros3_df88_test.go});$GOMAXPROCS"
cd ma2713/src
tests='^(TestMA2713UniqueReadRingExact|TestDF87WholePlanCoversEveryReference|TestDF87WholeLogicalDamageEqualsIncumbent|TestDF87WholeDamageAfterScanEqualsIncumbent|TestDF88WholeDamageBetweenReads|TestDF88WholeWindowsEqualOnePlan)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=220s
run_phase paired ../raw/paired.log go test -short -v -run '^TestMA2713PairedNoReuseExecution$' -count=1 -timeout=275s
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -count=1 -timeout=215s
printf '0\n' >../run.exit
