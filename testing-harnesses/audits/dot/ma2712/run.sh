#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2712/run.exit || exit 0
test "$(cat ma2709/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2709/src"; source="$base/zeros3.go"
test "$(git hash-object "$source")" = "$(cat ma2709/raw/engine.blob)"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2712/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2712/src/;done
python3 ma2712/generate.py "$source" ma2712/src/zeros3.go ma2712/stock_plan_test.go
gofmt -w ma2712/{sequence_reuse_test.go,stock_plan_test.go,src/zeros3.go}
cp ma2712/{sequence_reuse_test.go,stock_plan_test.go} ma2712/src/
(diff -u --label a/zeros3.go --label b/zeros3.go "$source" ma2712/src/zeros3.go || [[ $? == 1 ]]) >ma2712/inplace-verification-reference-buffer.patch
git hash-object ma2712/src/zeros3.go >ma2712/raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2712/src/{zeros3.go,sequence_reuse_test.go,stock_plan_test.go,zeros3_df87_test.go,zeros3_df88_test.go});$GOMAXPROCS"
cd ma2712/src
tests='^(TestMA2712SequenceReuseExact|TestDF87WholePlanCoversEveryReference|TestDF87WholeLogicalDamageEqualsIncumbent|TestDF87WholeDamageAfterScanEqualsIncumbent|TestDF88WholeDamageBetweenReads|TestDF88WholeWindowsEqualOnePlan)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=220s
run_phase bench ../raw/bench.log go test -short -run '^$' -bench '^BenchmarkMA2712SequenceReuse$' -benchmem -benchtime=115ms -count=4 -timeout=195s
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -count=1 -timeout=215s
printf '0\n' >../run.exit
