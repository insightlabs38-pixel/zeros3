#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2326/run.exit ] || exit 0
python3 run-tools/reclaim-generated-space.py
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2326/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
test "$(cat ma2325/run.exit)" = 0
base="$PWD/recovery-df82-83-0796cc9"
test "$(git hash-object "$base/zeros3.go")" = 649a7525f33c60466fbab33a24e5dac106814c97
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2326/src/; done
rm -f ma2326/src/zeros3.go
cp "$base/zeros3.go" ma2326/src/
python3 ma2326/generate.py ma2326/src/zeros3.go
python3 ma2320/generate-test.py ma2318/ma2318_test.go ma2326/tmp/mixed.go
python3 ma2321/generate-test.py ma2326/tmp/mixed.go ma2326/tmp/fixed.go
python3 ma2325/generate-test.py ma2326/tmp/fixed.go ma2326/tmp/borrow.go
python3 ma2326/generate-test.py ma2326/tmp/borrow.go ma2326/src/ma2326_test.go
gofmt -w ma2326/src/ma2326_test.go
cd ma2326/src
export LR631_CORPUS="$PWD/../../lr621/corpus" LR642_EXT4="$PWD/../tmp"
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2326_test.go);$GOMAXPROCS"
run_phase probe ../raw/native.log env ZEROS3_REMOTE_DISK_CACHE_MIB=0 TMPDIR="$PWD/../tmp" GOTMPDIR="$tmp" go test -short -v -run "^TestMA2326TwoChoiceRangeSweep$" -count=1 -timeout=640s
printf '0\n' >../run.exit
