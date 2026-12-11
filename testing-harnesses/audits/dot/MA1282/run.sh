#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
test "$(cat ma1277/run.exit)" = 0
buildtmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"
trap 'rm -rf -- "$buildtmp"' EXIT
export GOTMPDIR="$buildtmp"
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=1 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1277/tmp"
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1277/src/{zeros3,ma1277_test}.go);GOMAXPROCS=1"
cd ma1277/src
run_phase oneproc ../../ma1282/raw/oneproc.log go test -short -v -run '^TestMA1277OffloadIndexOverlap$' -count=1 -timeout=240s
grep -q '^--- PASS: TestMA1277OffloadIndexOverlap ' ../../ma1282/raw/oneproc.log
test "$(grep -c 'index_file=' ../../ma1282/raw/oneproc.log)" = 54
printf '0\n' >../../ma1282/run.exit
