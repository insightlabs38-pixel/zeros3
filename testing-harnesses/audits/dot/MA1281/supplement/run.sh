#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1400 9
test "$(cat ma1281/run.exit)" = 0
buildtmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"
trap 'rm -rf -- "$buildtmp"' EXIT
export GOTMPDIR="$buildtmp"
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1281/tmp"
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1281/src/{zeros3,ma1257_test}.go)"
cd ma1281/src
selection='^TestDF23(RemoteSpanRaw|RemoteSpanBlocked|RebalanceRecodeOffload|ReadIndexParse)$'
run_phase compressed ../../ma1281-supplement/raw/compressed.log go test -short -v -run "$selection" -count=1 -timeout=160s
run_phase compressed-race ../../ma1281-supplement/raw/compressed-race.log go test -race -short -v -run "$selection" -count=1 -timeout=190s
for f in compressed compressed-race;do test "$(grep -c '^--- PASS: TestDF23' ../../ma1281-supplement/raw/"$f".log)" = 4;done
printf '0\n' >../../ma1281-supplement/run.exit
