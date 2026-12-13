#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2692/run.exit || exit 0
test "$(cat ma2683/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2683/src"; source="$base/zeros3.go"
test "$(git hash-object "$source")" = "$(cat ma2683/raw/engine.blob)"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2692/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2692/src/;done
export MA2683_CURL="$r/lr735/fixture/curl-8.24.0.tar.gz" MA2683_SOURCE="$r/ma2667/stage/baseline.go"
python3 ma2692/generate.py "$source" ma2692/src/zeros3.go
gofmt -w ma2692/src/zeros3.go
cp ma2685/wide_manifest_test.go ma2692/src/
(diff -u --label a/zeros3.go --label b/zeros3.go "$source" ma2692/src/zeros3.go || [[ $? == 1 ]]) >ma2692/bundle-read-binary-digests-directly.patch
git hash-object ma2692/src/zeros3.go >ma2692/raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2692/src/{zeros3.go,wide_manifest_test.go,manifest_pass_test.go,stock_manifest_test.go,zeros3_df89_90_test.go,zeros3_df90_test.go} "$MA2683_CURL");$GOMAXPROCS"
cd ma2692/src
tests='^(TestMA2685WideManifestProjectionKeepsExactOrder|TestMA2683OneManifestPassPreservesDescriptors|TestDF89DF90SnapshotBundleRestoreLifecycle|TestDF90ExportCanonicalAcrossStoreHistories|TestDF90ImportFormatEffects)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=180s
run_phase bench ../raw/bench.log go test -short -run '^$' -bench '^BenchmarkMA2685WideManifests$' -benchmem -benchtime=125ms -count=5 -timeout=220s
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -count=1 -timeout=170s
printf '0\n' >../run.exit
