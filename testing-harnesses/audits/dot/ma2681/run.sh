#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 2700 9
test ! -f ma2681/run.exit || exit 0
for n in 2676 2680;do test "$(cat ma$n/run.exit)" = 0;done
python3 run-tools/cache-reclaim.py "$d/cache"
base="$r/ma2680/src"
old="$r/ma2681/older/zeros3.go"
source="$base/zeros3.go"
dense="$r/ma2676/tmp/build-amd64"
test "$(git hash-object "$old")" = 26d4845f8fcf95fcc08a7be1edf800038a39836a
test "$(git hash-object "$source")" = "$(cat ma2680/raw/engine.blob)"
test "$(git hash-object ma2676/src/zeros3.go)" = 54f01f573f2c01c3208f668510d04d474c40e26a
test -x "$dense"
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$r/ma2681/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
export MA2681_DENSE="$dense" ZEROS3_TEST_PRE_FB16="$r/ma2681/tmp/pre-fb16"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$old");$GOMAXPROCS"
if [ ! -x "$ZEROS3_TEST_PRE_FB16" ];then rm -f ma2681/raw/older-build.log.older-build.sha256;fi
run_phase older-build ma2681/raw/older-build.log env CGO_ENABLED=0 go build -o "$ZEROS3_TEST_PRE_FB16" "$old"
test -x "$ZEROS3_TEST_PRE_FB16"
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2681/src/;done
rm -f -- ma2681/src/zeros3.go; cp "$source" ma2681/src/zeros3.go
gofmt -w ma2681/dense_process_test.go
cp ma2681/dense_process_test.go ma2681/src/
AUDIT_INPUT_KEY="$AUDIT_INPUT_KEY;$(sha256sum "$source" "$dense" "$ZEROS3_TEST_PRE_FB16" ma2681/src/{dense_process_test.go,zeros3_fb16_projection_test.go})"
cd ma2681/src
tests='^(TestMA2681SparseAndActualDenseProcessesReplicateExact|TestFB16ActualOlderPeer)$'
run_phase focus ../raw/focus.log go test -short -v -run "$tests" -count=2 -timeout=110s
run_phase race ../raw/race.log go test -race -short -v -run "$tests" -count=1 -timeout=120s
printf '0\n' >../run.exit
