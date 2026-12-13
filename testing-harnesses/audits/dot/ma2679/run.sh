#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2400 9
test ! -f ma2679/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache"
base="$r/ma2508/tmp/base"; original="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$original")" = fdb3c553890488ad1c9da2f38c94a96513e60944
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2679/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
export MA2679_CMAKE="$r/lr735/fixture/cmake-4.3.6.tar.gz" MA2679_SOURCE="$original"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2679/src/;done
rm -- ma2679/src/zeros3_test.go; cp ma2667/stage/root-zeros3_test.go ma2679/src/zeros3_test.go
test "$(git hash-object ma2679/src/zeros3_test.go)" = e3c95486192ec14bcd7a920bb70e0d43c0e1af2d
cp ma2667/stage/zeros3_df*_test.go ma2679/src/
python3 ma2679/generate.py "$original" ma2679/src/zeros3.go ma2679/stock_proof_test.go
gofmt -w ma2679/{proof_buffers_test.go,stock_proof_test.go,src/zeros3.go}
cp ma2679/{proof_buffers_test.go,stock_proof_test.go} ma2679/src/
(diff -u --label a/zeros3.go --label b/zeros3.go "$original" ma2679/src/zeros3.go || [[ $? == 1 ]]) >ma2679/bounded-import-proof-copy-reuse.patch
git hash-object ma2679/src/zeros3.go >ma2679/raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2679/src/{zeros3.go,proof_buffers_test.go,stock_proof_test.go,zeros3_test.go,zeros3_df90_test.go,zeros3_df89_90_test.go} "$MA2679_CMAKE");$GOMAXPROCS"
cd ma2679/src
tests='^(TestMA2679BundleProofCopiesStayExactOnHealthyReuse|TestDF90ImportProofsRepairAndFailClosed|TestDF90ImportPacksOnlyMissingContent|TestDF89DF90SnapshotBundleRestoreLifecycle)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=170s
run_phase bench ../raw/bench.log go test -short -run '^$' -bench '^BenchmarkMA2679VerifiedReplay$' -benchmem -benchtime=120ms -count=5 -timeout=180s
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -count=1 -timeout=170s
printf '0\n' >../run.exit
