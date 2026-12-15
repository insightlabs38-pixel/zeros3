#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
for s in ma3372 ma3373 ma3374;do test "$(cat "$s/run.exit")" = 0;done
exec bash run-tools/qualify-df103.sh ma3380 age-only-stored-history-plans '^(TestMA3380(PublishedAgeDensity|StoredOrderAndErrors)|TestPrune_(SelectTable|PlanScopeAndValidation|DeletedBucketHistoryIsPruneable|ApplyBatchedFramesMatchReplay|SnapshotSurvivesPruneThenGC)|TestDF100PruneCheckpointCuts|TestDF45ProducerIdentity)$' 9 2
