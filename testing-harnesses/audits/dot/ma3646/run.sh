#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3634/run.exit)" = 0
runtime='TestMA3646LargeNativeFrames|TestPrune_(CrashBoundaries|ApplyBatchedFramesMatchReplay|ReplayRejectsMalformedAndToleratesAbsent|SnapshotSurvivesPruneThenGC)|TestDF100PruneCheckpointCuts'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=6 bash run-tools/qualify-df103.sh ma3646 bounded-prune-frame-reuse "^($runtime|TestDF45ProducerIdentity)$" 7 1
