#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2715/run.exit || exit 0
test "$(cat ma2709/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2709/src"; source="$base/zeros3.go"
test "$(git hash-object "$source")" = "$(cat ma2709/raw/engine.blob)"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2715/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2715/src/;done
python3 ma2715/generate.py "$source" ma2715/src/zeros3.go
gofmt -w ma2715/{issue_slots_test.go,src/zeros3.go}
cp ma2715/issue_slots_test.go ma2715/src/
(diff -u --label a/zeros3.go --label b/zeros3.go "$source" ma2715/src/zeros3.go || [[ $? == 1 ]]) >ma2715/lazy-verification-single-issue-slots.patch
git hash-object ma2715/src/zeros3.go >ma2715/raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2715/src/{zeros3.go,issue_slots_test.go,zeros3_df87_test.go,zeros3_df88_test.go});$GOMAXPROCS"
cd ma2715/src
tests='^(TestMA2715IssueSlotsStableAndParallel|TestMA2715ConcurrentReportsSharePage|TestDF87WholeLogicalDamageEqualsIncumbent|TestDF87WholeDamageAfterScanEqualsIncumbent|TestDF88WholeDamageBetweenReads|TestDF88WholeWindowsEqualOnePlan)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=220s
run_phase bench ../raw/bench.log go test -short -run '^$' -bench '^BenchmarkMA2715IssueTables$' -benchmem -benchtime=115ms -count=4 -timeout=195s
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -count=1 -timeout=215s
printf '0\n' >../run.exit
