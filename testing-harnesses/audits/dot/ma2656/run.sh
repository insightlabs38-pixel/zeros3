#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2656/run.exit ]||exit 0
base="$PWD/ma2508/tmp/base"
test "$(git hash-object ma2601/original/zeros3.go)" = 534f2779a796faab95f6c4f7f47b0a513de2fa9b
test "$(git hash-object ma2601/original/zeros3_df88_test.go)" = 5053b11312a3025d87bb143752813f1dd94ab7ce
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2656/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2656/src/;done
test "$(cat ma2655/run.exit)" = 0
python3 ma2656/patch.py ma2646/src/zeros3.go ma2656/src/zeros3.go ma2655/budget_test.go probe
cp ma2601/original/zeros3_df88_test.go ma2656/ma2656_test.go ma2656/src/
gofmt -w ma2656/src/{zeros3,ma2656_test}.go
git hash-object ma2656/src/zeros3.go >ma2656/raw/engine.blob
export MA2656_curl="$PWD/lr735/fixture/curl-8.24.0.tar.gz"
export MA2656_cmake="$PWD/lr735/fixture/cmake-4.3.6.tar.gz"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2656/src/{zeros3,zeros3_df88_test,ma2656_test}.go "$MA2656_curl" "$MA2656_cmake");$GOMAXPROCS"
cd ma2656/src
t='^(TestMA2656SignedReplicaPlanningBound|TestDF86ReplicationWindowsOverlap|TestDF86ReplicationWindowFailureFallsBack)$'
run_phase focus ../raw/focus.log go test -short -v -run "$t" -count=1 -timeout=205s
test "$(grep -c 'MA2656 corpus=' ../raw/focus.log)" = 30
run_phase race ../raw/race.log go test -race -short -v -run "$t" -count=1 -timeout=205s
printf '0\n' >../run.exit
