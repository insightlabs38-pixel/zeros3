#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2726/run.exit || exit 0
test "$(cat ma2709/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2709/src"; source="$base/zeros3.go"
test "$(git hash-object "$source")" = "$(cat ma2709/raw/engine.blob)"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2726/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2726/src/;done
python3 ma2726/generate.py "$source" ma2726/src/zeros3.go ma2726/stock_plan_test.go
gofmt -w ma2726/{pack_batch_views_test.go,stock_plan_test.go,src/zeros3.go}
cp ma2726/{pack_batch_views_test.go,stock_plan_test.go} ma2726/src/
(diff -u --label a/zeros3.go --label b/zeros3.go "$source" ma2726/src/zeros3.go || [[ $? == 1 ]]) >ma2726/pack-batches-into-finalized-slices.patch
git hash-object ma2726/src/zeros3.go >ma2726/raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2726/src/{zeros3.go,pack_batch_views_test.go,stock_plan_test.go,zeros3_p3_test.go,zeros3_test.go});$GOMAXPROCS"
cd ma2726/src
tests='^(TestMA2726PackBatchBoundariesExact|TestMA2726StagedPackBytesMatchStockBatches|TestPack_PlanBatchesBoundaries|TestPack_CompactIsDeterministicAndRepeatedHashesPackOnce|TestP3_RepackPipelineWritesIdenticalPacks|TestTierRebalance_MixedPacksAreRewritten|TestLocality_RebalanceSplitKeepsSourceOrderPerTier)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=220s
run_phase bench ../raw/bench.log go test -short -run '^$' -bench '^BenchmarkMA2726PackBatchViews$' -benchmem -benchtime=115ms -count=4 -timeout=195s
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -count=1 -timeout=215s
printf '0\n' >../run.exit
