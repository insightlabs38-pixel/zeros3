#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2689/run.exit || exit 0
test "$(cat ma2680/run.exit)" = 0
python3 run-tools/cache-reclaim.py "$d/cache"
. ./run-tools/run_phase.sh
base="$r/ma2680/src"; source="$base/zeros3.go"
test "$(git hash-object "$source")" = "$(cat ma2680/raw/engine.blob)"
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2689/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2689/src/;done
export MA2689_CMAKE="$r/lr735/fixture/cmake-4.3.6.tar.gz"
test "$(git hash-object "$source")" = efb100e4a40ed834092486e58c077c0543e1c0f6
cp "$source" ma2689/src/zeros3.go
python3 ma2689/generate.py "$source" ma2684/src/zeros3.go ma2689/cold_variants_test.go
gofmt -w ma2689/{cold_projection_test.go,cold_variants_test.go}
cp ma2689/{cold_projection_test.go,cold_variants_test.go} ma2689/src/
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2689/src/{zeros3.go,cold_projection_test.go,cold_variants_test.go} "$MA2689_CMAKE");$GOMAXPROCS"
cd ma2689/src
tests='^(TestMA2689ProjectionColdBuildExact|TestFB16SignedProjectionReplication)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=1 -timeout=190s
run_phase bench ../raw/bench.log go test -short -run '^$' -bench '^BenchmarkMA2689ProjectionColdBuild$' -benchmem -benchtime=110ms -count=5 -timeout=260s
run_phase race ../raw/race.log go test -race -short -v -run '^TestMA2689ProjectionColdBuildExact$' -count=1 -timeout=200s
printf '0\n' >../run.exit
