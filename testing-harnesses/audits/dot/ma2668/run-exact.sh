#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
if [[ -f ma2668/run.exit && $(<ma2668/run.exit) == 0 ]];then exit 0;fi
python3 run-tools/cache-reclaim.py "$d/cache"
base="$r/ma2508/tmp/base"; original="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$original")" = fdb3c553890488ad1c9da2f38c94a96513e60944
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2668/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
export MA2668_CMAKE="$r/lr735/fixture/cmake-4.3.6.tar.gz" MA2668_SOURCE="$original"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2668/src/;done
rm -- "ma2668/src/zeros3_test.go"
cp ma2667/stage/root-zeros3_test.go "ma2668/src/zeros3_test.go"
test "$(git hash-object "ma2668/src/zeros3_test.go")" = e3c95486192ec14bcd7a920bb70e0d43c0e1af2d
cp ma2667/stage/zeros3_df*_test.go ma2668/src/
for arm in raw labels;do python3 ma2668/generate.py "$original" "ma2668/tmp/$arm.go" "$arm";done
python3 ma2668/generate.py "$original" ma2668/src/zeros3.go both
python3 ma2668/extract-controls.py "$original" ma2668/tmp/raw.go ma2668/tmp/labels.go ma2668
gofmt -w ma2668/{bundle_buffers_test.go,arm_*_test.go,src/zeros3.go}
cp ma2668/{bundle_buffers_test.go,arm_*_test.go} ma2668/src/
(diff -u --label a/zeros3.go --label b/zeros3.go "$original" ma2668/src/zeros3.go || [[ $? == 1 ]]) >ma2668/bundle-reader-scratch-and-labels.patch
git hash-object ma2668/src/zeros3.go >ma2668/raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2668/src/{zeros3.go,bundle_buffers_test.go,arm_*_test.go,zeros3_df89_90_test.go,zeros3_df90_test.go} "$MA2668_CMAKE" "$original");$GOMAXPROCS"
cd ma2668/src
tests='^(TestMA2668ExactBundleRecordsAcrossReaderVariants|TestDF89DF90SnapshotBundleRestoreLifecycle|TestDF90ReaderPipelineOrderAndErrorPrecedence|TestDF90ExportCanonicalAcrossStoreHistories|TestDF90ImportFormatEffects)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=150s
run_phase bench ../raw/bench.log go test -short -run '^$' -bench '^BenchmarkMA2668VerifiedRead$' -benchmem -benchtime=100ms -count=5 -timeout=230s
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -count=1 -timeout=160s
printf '0\n' >../run.exit
