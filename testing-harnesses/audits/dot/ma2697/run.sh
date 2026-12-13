#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2697/run.exit || exit 0
test "$(cat ma2690/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2690/src"; source="$base/zeros3.go"
test "$(git hash-object "$source")" = "$(cat ma2690/raw/engine.blob)"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2697/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2697/src/;done
python3 ma2697/generate.py "$source" ma2697/src/zeros3.go ma2697/stock_worker_test.go
gofmt -w ma2697/{worker_compressors_test.go,stock_worker_test.go,src/zeros3.go}
cp ma2697/{worker_compressors_test.go,stock_worker_test.go} ma2697/src/
(diff -u --label a/zeros3.go --label b/zeros3.go "$source" ma2697/src/zeros3.go || [[ $? == 1 ]]) >ma2697/lazy-bundle-worker-compressors.patch
git hash-object ma2697/src/zeros3.go >ma2697/raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2697/src/{zeros3.go,worker_compressors_test.go,stock_worker_test.go,zeros3_df89_90_test.go,zeros3_df90_test.go});$GOMAXPROCS"
cd ma2697/src
tests='^(TestMA2697WorkerCompressionExact|TestDF89DF90SnapshotBundleRestoreLifecycle|TestDF90ExportCanonicalAcrossStoreHistories)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=195s
run_phase bench ../raw/bench.log go test -short -run '^$' -bench '^BenchmarkMA2697WorkerCompression$' -benchmem -benchtime=110ms -count=4 -timeout=210s
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -count=1 -timeout=185s
printf '0\n' >../run.exit
