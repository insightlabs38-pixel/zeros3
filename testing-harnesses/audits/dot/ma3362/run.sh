#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3354/run.exit)" = 0
exec bash run-tools/qualify-df103.sh ma3362 ordered-validated-prune-plans '^(TestMA3362(PublishedPlans|PinnedCounts)|TestPrune_(SelectTable|PlanScopeAndValidation|DeletedBucketHistoryIsPruneable|DryRunMakesNoChange|ApplyBatchedFramesMatchReplay|SnapshotSurvivesPruneThenGC)|TestDF45ProducerIdentity)$' 9 2
