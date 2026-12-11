#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
test "$(git hash-object recovery-df6970/src/zeros3.go)" = a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3
test -f ma1179/raw/focused.log.focused.sha256
grep -q '^--- PASS: TestMA1179GuardedTierPlan ' ma1179/raw/focused.log
test ! -s ma1179/raw/producer-key-diff.log
cmp ma1179/{src,reconstructed}/zeros3.go
sha256sum -c ma1179/raw/source-pins.txt
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1179/tmp"
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma1179/src/{zeros3,ma1179_test}.go)"
cd ma1179/src
run_phase race ../raw/race.log go test -race -short -v -run '^Test(DF45ProducerIdentity|MA1179GuardedTierPlan|Tier_LifecycleCompactMoveReads|Tier_MoveExistingTarget)$' -count=1 -timeout=240s
grep -q '^--- PASS: TestMA1179GuardedTierPlan ' ../raw/race.log
printf '0\n' >../run.exit
