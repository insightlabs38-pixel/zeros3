#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2706/run.exit || exit 0
test "$(cat ma2700/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2700/src"; source="$base/zeros3.go"
test "$(git hash-object "$source")" = "$(cat ma2700/raw/engine.blob)"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2706/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2706/src/;done
export MA2690_CURL="$r/lr735/fixture/curl-8.24.0.tar.gz"
test "$(git hash-object "$source")" = c46912a3a8a9f8f4167c541cac37f62c09b258c4
python3 ma2706/generate.py "$source" ma2706/src/zeros3.go ma2706/stock_sort_test.go
gofmt -w ma2706/{stock_sort_test.go,exact_order_test.go,src/zeros3.go}
cp ma2706/{stock_sort_test.go,exact_order_test.go} ma2706/src/
(diff -u --label a/zeros3.go --label b/zeros3.go "$source" ma2706/src/zeros3.go || [[ $? == 1 ]]) >ma2706/guarded-bundle-inventory-sort.patch
git hash-object ma2706/src/zeros3.go >ma2706/raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2706/src/{zeros3.go,stock_sort_test.go,exact_order_test.go,zeros3_df89_90_test.go,zeros3_df90_test.go} "$MA2690_CURL");$GOMAXPROCS"
cd ma2706/src
tests='^(TestMA2706ProductionBundleSortExact|TestMA2690DeltaExportExact|TestMA2685WideManifestProjectionKeepsExactOrder|TestDF89DF90SnapshotBundleRestoreLifecycle|TestDF90ExportCanonicalAcrossStoreHistories)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=210s
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -count=1 -timeout=200s
printf '0\n' >../run.exit
