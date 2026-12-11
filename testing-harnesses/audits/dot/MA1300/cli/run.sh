#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1400 9
test "$(cat ma1300/run.exit)" = 0
if grep -q '^--- PASS: TestMA1300CheckpointCLIHistoryRestore ' ma1300/raw/focused.log;then
 cp ma1300/raw/focused.log ma1300-cli/raw/cli.log
 printf '0\n' >ma1300-cli/run.exit
 exit
fi
buildtmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"
trap 'rm -rf -- "$buildtmp"' EXIT
export GOTMPDIR="$buildtmp"
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1300/tmp"
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1300/src/{zeros3,ma1300_test}.go)"
cd ma1300/src
run_phase cli ../../ma1300-cli/raw/cli.log go test -short -v -run '^TestMA1300CheckpointCLIHistoryRestore$' -count=1 -timeout=180s
grep -q '^--- PASS: TestMA1300CheckpointCLIHistoryRestore ' ../../ma1300-cli/raw/cli.log
printf '0\n' >../../ma1300-cli/run.exit
