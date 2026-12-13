#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2690/run.exit || exit 0
test "$(cat ma2683/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2683/src"; source="$base/zeros3.go"
test "$(git hash-object "$source")" = "$(cat ma2683/raw/engine.blob)"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2690/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2690/src/;done
export MA2690_CURL="$r/lr735/fixture/curl-8.24.0.tar.gz"
python3 ma2690/generate.py "$source" ma2690/src/zeros3.go ma2690/stock_delta_export_test.go
gofmt -w ma2690/{delta_classification_test.go,stock_delta_export_test.go,src/zeros3.go}
cp ma2690/{delta_classification_test.go,stock_delta_export_test.go} ma2690/src/
(diff -u --label a/zeros3.go --label b/zeros3.go "$source" ma2690/src/zeros3.go || [[ $? == 1 ]]) >ma2690/delta-inventory-count-and-bitmap.patch
git hash-object ma2690/src/zeros3.go >ma2690/raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2690/src/{zeros3.go,delta_classification_test.go,stock_delta_export_test.go,zeros3_df89_90_test.go,zeros3_df90_test.go} "$MA2690_CURL");$GOMAXPROCS"
cd ma2690/src
tests='^(TestMA2690DeltaExportExact|TestDF89DF90SnapshotBundleRestoreLifecycle|TestDF90ExportCanonicalAcrossStoreHistories)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=180s
run_phase bench ../raw/bench.log go test -short -run '^$' -bench '^BenchmarkMA2690DeltaClassify$' -benchmem -benchtime=125ms -count=5 -timeout=200s
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -count=1 -timeout=170s
printf '0\n' >../run.exit
