#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3610/run.exit)" = 0
runtime='TestMA3620(NativePlan|Cutoff)|TestPrune_(SelectTable|PlanScopeAndValidation|DeletedBucketHistoryIsPruneable|DryRunMakesNoChange|ApplyBatchedFramesMatchReplay|SnapshotSurvivesPruneThenGC|SharedAndRestoredRootsStayPinned)'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=9 bash run-tools/qualify-df103.sh ma3620 bounded-history-prune-selection "^($runtime|TestDF45ProducerIdentity)$" 10 2
