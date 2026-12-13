#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2720/run.exit || exit 0
test "$(cat ma2709/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2709/src"; source="$base/zeros3.go"
test "$(git hash-object "$source")" = "$(cat ma2709/raw/engine.blob)"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2720/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2720/src/;done
python3 ma2720/generate.py "$source" ma2720/src/zeros3.go ma2720/stock_consolidate_test.go
gofmt -w ma2720/{consolidate_test.go,stock_consolidate_test.go,src/zeros3.go}
cp ma2720/{consolidate_test.go,stock_consolidate_test.go} ma2720/src/
(diff -u --label a/zeros3.go --label b/zeros3.go "$source" ma2720/src/zeros3.go || [[ $? == 1 ]]) >ma2720/index-small-repack-candidates.patch
git hash-object ma2720/src/zeros3.go >ma2720/raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2720/src/{zeros3.go,consolidate_test.go,stock_consolidate_test.go,zeros3_df21_layout_linux_test.go,zeros3_test.go});$GOMAXPROCS"
cd ma2720/src
tests='^(TestMA2720TierConsolidationExact|TestDF21ConsolidateSmallPacks|TestRepack_SourcePackLimitAcrossReopen|TestRepack_ControlledUtilizationMatrix)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=220s
run_phase bench ../raw/bench.log go test -short -run '^$' -bench '^BenchmarkMA2720TierConsolidation$' -benchmem -benchtime=115ms -count=4 -timeout=195s
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -count=1 -timeout=215s
printf '0\n' >../run.exit
