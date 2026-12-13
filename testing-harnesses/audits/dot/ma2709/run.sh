#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2709/run.exit || exit 0
test "$(cat ma2705/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2705/src"; source="$base/zeros3.go"
test "$(git hash-object "$source")" = "$(cat ma2705/raw/engine.blob)"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2709/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2709/src/;done
test "$(git hash-object "$source")" = c0384497b24ef7e1b7c8ce029e976dab1ad9135a
python3 ma2709/generate.py "$source" ma2709/src/zeros3.go ma2709/stock_groups_test.go
gofmt -w ma2709/{group_scratch_test.go,stock_groups_test.go,src/zeros3.go}
cp ma2709/{group_scratch_test.go,stock_groups_test.go} ma2709/src/
(diff -u --label a/zeros3.go --label b/zeros3.go "$source" ma2709/src/zeros3.go || [[ $? == 1 ]]) >ma2709/reuse-whole-verification-group-scratch.patch
git hash-object ma2709/src/zeros3.go >ma2709/raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2709/src/{zeros3.go,group_scratch_test.go,stock_groups_test.go,zeros3_df87_test.go,zeros3_df88_test.go});$GOMAXPROCS"
cd ma2709/src
tests='^(TestMA2709GroupingScratchExact|TestDF87WholePlanCoversEveryReference|TestDF87WholeLogicalDamageEqualsIncumbent|TestDF88WholeDamageBetweenReads|TestDF88WholeWindowsEqualOnePlan)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=210s
run_phase bench ../raw/bench.log go test -short -run '^$' -bench '^BenchmarkMA2709GroupAndPlan$' -benchmem -benchtime=130ms -count=5 -timeout=200s
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -count=1 -timeout=195s
printf '0\n' >../run.exit
