#!/usr/bin/env bash
# Call from the checkpoint workspace: bash resume-clean-tier.sh ma1180
# Use only after inspecting attempt logs and confirming an infrastructure
# interruption. A test failure is evidence, not a reason to rerun blindly.
set -euo pipefail
stage="${1:?choose ma1179, ma1180 or ma1181}"
case "$stage" in
 ma1179) tests='DF45ProducerIdentity|MA1179GuardedTierPlan|Tier_LifecycleCompactMoveReads|Tier_MoveExistingTarget'; primary=MA1179GuardedTierPlan ;;
 ma1180) tests='DF45ProducerIdentity|MA1180TierStatus|Tier_LifecycleCompactMoveReads|Tier_MoveExistingTarget'; primary=MA1180TierStatus ;;
 ma1181) tests='DF45ProducerIdentity|MA1181TierCopy|Tier_LifecycleCompactMoveReads|Tier_MoveExistingTarget|Tier_MoveCrashPoints'; primary=MA1181TierCopy ;;
 *) exit 64 ;;
esac
test -d "$stage/src"
if grep -qx 0 "$stage/run.exit" 2>/dev/null;then exit 0;fi
root="$(pwd)";base="$(dirname "$root")"
exec 9>native-stage-0329.lock;flock -w 1200 9
test "$(git hash-object recovery-df6970/src/zeros3.go)" = a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3
test -s "$stage/raw/source-pins.txt" && test -f "$stage/raw/producer-key-diff.log" && test ! -s "$stage/raw/producer-key-diff.log"
cmp "$stage"/{src,reconstructed}/zeros3.go
sha256sum -c "$stage/raw/source-pins.txt"
export PATH="$base/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$base/cache" TMPDIR="$root/$stage/tmp"
. ./recovery-df67/audit/run-tools/run_phase.sh
export AUDIT_INPUT_KEY="$(go version);$(sha256sum "$stage/src/zeros3.go" "$stage/src/${stage}_test.go")"
cd "$stage/src"
# Completed lanes are retained only when their saved command+source key matches.
run_phase focused ../raw/focused.log go test -short -v -run "^Test($tests)$" -count=1 -timeout=180s
run_phase race ../raw/race.log go test -race -short -v -run "^Test($tests)$" -count=1 -timeout=240s
for log in focused race;do grep -q "^--- PASS: Test$primary " "../raw/$log.log";done
printf '0\n' >../run.exit
