#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2696/run.exit || exit 0
test "$(cat ma2682/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2682/src"; source="$base/zeros3.go"
test "$(git hash-object "$source")" = "$(cat ma2682/raw/engine.blob)"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2696/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2696/src/;done
export MA2696_CMAKE="$r/lr735/fixture/cmake-4.3.6.tar.gz" MA2681_DENSE="$r/ma2676/tmp/build-amd64" ZEROS3_TEST_PRE_FB16="$r/ma2681/tmp/pre-fb16"
python3 ma2696/generate.py "$source" ma2696/src/zeros3.go ma2696/old_hint_positions_test.go
gofmt -w ma2696/{old_hint_positions_test.go,hint_positions_test.go,src/zeros3.go}
cp ma2696/{old_hint_positions_test.go,hint_positions_test.go} ma2696/src/
(diff -u --label a/zeros3.go --label b/zeros3.go "$source" ma2696/src/zeros3.go || [[ $? == 1 ]]) >ma2696/projection-append-small-multisets.patch
git hash-object ma2696/src/zeros3.go >ma2696/raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2696/src/{zeros3.go,hint_positions_test.go,old_hint_positions_test.go,zeros3_fb16_projection_test.go} "$MA2696_CMAKE" "$MA2681_DENSE" "$ZEROS3_TEST_PRE_FB16");$GOMAXPROCS"
cd ma2696/src
tests='^(TestMA2696HintMultisetsAndOrderingExact|TestFB16ProjectionRandomized|TestFB16SignedProjectionReplication|TestMA2681SparseAndActualDenseProcessesReplicateExact|TestFB16ActualOlderPeer)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=185s
run_phase bench ../raw/bench.log go test -short -run '^$' -bench '^BenchmarkMA2696HintPositions$' -benchmem -benchtime=100ms -count=5 -timeout=210s
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -count=1 -timeout=175s
printf '0\n' >../run.exit
