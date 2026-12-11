#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1400 9
test "$(cat ma1312/run.exit)" = 0
buildtmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"
trap 'rm -rf -- "$buildtmp"' EXIT
export GOTMPDIR="$buildtmp"
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1312/tmp"
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1312/src/{zeros3,ma1312_test}.go)"
cd ma1312/src
run_phase crash ../../ma1312-crash/raw/crash.log go test -short -v -run '^TestPrune_CrashBoundaries$' -count=1 -timeout=140s
run_phase crash-race ../../ma1312-crash/raw/crash-race.log go test -race -short -v -run '^TestPrune_CrashBoundaries$' -count=1 -timeout=170s
for lane in crash crash-race;do
 grep -q '^--- PASS: TestPrune_CrashBoundaries ' ../../ma1312-crash/raw/"$lane".log
 test "$(grep -c '^    --- PASS: TestPrune_CrashBoundaries/' ../../ma1312-crash/raw/"$lane".log)" = 8
done
printf '0\n' >../../ma1312-crash/run.exit
