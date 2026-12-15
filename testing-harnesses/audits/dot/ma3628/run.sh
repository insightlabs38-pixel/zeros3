#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3618/run.exit)" = 0
runtime='TestMA3628NativeForgetPlan|TestDF48(MemoMarkMatchesFullScan|MemoForgetsPrunedVersions|MemoBudget)|TestPrune_(ApplyBatchedFramesMatchReplay|CrashBoundaries|SnapshotSurvivesPruneThenGC)'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=7 bash run-tools/qualify-df103.sh ma3628 bounded-prune-memo-eviction "^($runtime|TestDF45ProducerIdentity)$" 8 1
