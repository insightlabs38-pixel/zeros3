#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d=$(dirname "$PWD")
exec 9>native-stage-0329.lock; flock -w 1200 9
test "$(cat lr488/run.exit)" = 0
a="$(df -B1 . | awk 'NR==2{print $4}')"
if [ "$a" -lt 1450000000 ]; then python3 maintenance-0044/cache_trim.py "$d/cache"; fi
buildtmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"
trap 'rm -rf -- "$buildtmp"' EXIT
export GOTMPDIR="$buildtmp"
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/lr488/tmp"
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum lr488/src/{zeros3,lr488_parallel_tiles_test}.go)"
cd lr488/src
run_phase race ../raw/race.log go test -race -short -v -run '^TestLR488ParallelTiles$/^rich=true$' -count=1 -timeout=240s
grep -q '^--- PASS: TestLR488ParallelTiles ' ../raw/race.log
printf '0\n' >../race.exit
