#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2735/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
owner="$r/ma2667/stage/baseline.go";base="$r/ma2729/src"
test "$(git hash-object "$owner")" = fdb3c553890488ad1c9da2f38c94a96513e60944
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2735/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,zeros3*_test.go};do ln -sf "$f" ma2735/src/;done
python3 ma2735/generate.py "$owner" ma2735/src/zeros3.go
gofmt -w ma2735/{pack_swap_test.go,src/zeros3.go}
cp ma2735/pack_swap_test.go ma2735/src/
(diff -u --label a/zeros3.go --label b/zeros3.go "$owner" ma2735/src/zeros3.go || [[ $? == 1 ]]) >ma2735/mark-pack-swap-once.patch
git hash-object ma2735/src/zeros3.go >ma2735/raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2735/src/{zeros3.go,pack_swap_test.go,zeros3_test.go,zeros3_b4_test.go});$GOMAXPROCS"
cd ma2735/src
tests='^(TestMA2735(ExactSwapBitmap|OnlineWideRetirement)|TestB4(PinTableCondemnReviveHold|DeadDigestReusedDuringPass|InFlightPutAcrossPass|OldReadersSurviveRetirement|SharedReaderProcessDefersUnlink))$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=240s
run_phase bench ../raw/bench.log go test -run '^$' -bench '^BenchmarkMA2735SwapPackIndices$' -benchmem -benchtime=110ms -count=4 -timeout=180s
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -count=1 -timeout=250s
printf '0\n' >../run.exit
