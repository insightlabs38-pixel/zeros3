#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3716/run.exit)" = 0
runtime='TestMA3726ColdAndOverlay|TestPrune_(SelectTable|PlanScopeAndValidation|DeletedBucketHistoryIsPruneable|DryRunMakesNoChange|ApplyBatchedFramesMatchReplay|ReplayRejectsMalformedAndToleratesAbsent|SnapshotSurvivesPruneThenGC)|TestDF100PruneCheckpoint'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=9 bash run-tools/qualify-df103.sh ma3726 zero-cache-segmented-history-prune "^($runtime|TestDF45ProducerIdentity)$" 10 2
