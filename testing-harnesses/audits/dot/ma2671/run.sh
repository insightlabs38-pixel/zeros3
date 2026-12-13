#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; r="$PWD"; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2400 9
test ! -f ma2671/run.exit || exit 0
python3 run-tools/cache-reclaim.py "$d/cache"
base="$r/ma2508/tmp/base"; original="$r/ma2667/stage/baseline.go"
test "$(git hash-object "$original")" = fdb3c553890488ad1c9da2f38c94a96513e60944
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2671/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
export MA2671_CMAKE="$r/lr735/fixture/cmake-4.3.6.tar.gz"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2671/src/;done
rm -- ma2671/src/zeros3_test.go; cp ma2667/stage/root-zeros3_test.go ma2671/src/zeros3_test.go
test "$(git hash-object ma2671/src/zeros3_test.go)" = e3c95486192ec14bcd7a920bb70e0d43c0e1af2d
python3 ma2666/generate.py "$original" ma2671/src/zeros3.go
python3 ma2671/extract-dispatch.py "$original" ma2671/src/zeros3.go ma2671/arms_test.go
gofmt -w ma2671/{arms_test.go,exact_dispatch_test.go,src/zeros3.go}
cp ma2671/{arms_test.go,exact_dispatch_test.go} ma2671/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2671/src/{zeros3.go,arms_test.go,exact_dispatch_test.go,zeros3_test.go} "$MA2671_CMAKE");$GOMAXPROCS"
git hash-object ma2671/src/zeros3.go >ma2671/raw/engine.blob
cd ma2671/src
tests='^(TestMA2671ExactDispatchAcrossCutovers|TestFB16SignedProjectionReplication|TestFB16ActualOlderPeer)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=130s
run_phase bench ../raw/bench.log go test -short -run '^$' -bench '^BenchmarkMA2671ArchiveProjection$' -benchmem -benchtime=60ms -count=5 -timeout=180s
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -count=1 -timeout=150s
printf '0\n' >../run.exit
