#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2398/run.exit ] || exit 0
test "$(cat ma2394/run.exit)" = 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2398/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
(cd lr621/corpus; sha256sum -c checks-2328.sha256)
probe="$PWD/ma2398/sweep.py"
cd ma2394/src
export LR631_CORPUS="$PWD/../../lr621/corpus"
test "$(git hash-object zeros3.go)" = e6faac2fd76cfd06024f51c99c9079028db7259b
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go ma2394_test.go slot_test.go "$probe" "$LR631_CORPUS"/checks-2328.sha256);$GOMAXPROCS"
rm -f ../tmp/ma2394-sweep.test
go test -c -o ../tmp/ma2394-sweep.test .
trap 'rm -f ../tmp/ma2394-sweep.test; rm -rf -- "$tmp"' EXIT
run_phase thresholds ../../ma2398/raw/native.log python3 "$probe" ../tmp/ma2394-sweep.test
test "$(grep -c '^MA2398 transition ' ../../ma2398/raw/native.log)" = 2
printf '0\n' >../../ma2398/run.exit
