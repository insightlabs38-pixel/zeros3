#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3365/run.exit)" = 0
exec bash run-tools/qualify-df103.sh ma3368 protected-prune-point '^(TestMA3368(ProtectedPublishedPoint|OverlayPointPrecedence)|TestPrune_(PlanScopeAndValidation|DeletedBucketHistoryIsPruneable|ApplyBatchedFramesMatchReplay|SnapshotSurvivesPruneThenGC)|TestDF100PruneCheckpointCuts|TestDF48MemoForgetsPrunedVersions|TestDF45ProducerIdentity)$' 9 2
