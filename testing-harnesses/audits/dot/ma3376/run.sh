#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
for s in ma3372 ma3373 ma3374;do test "$(cat "$s/run.exit")" = 0;done
exec bash run-tools/qualify-df103.sh ma3376 selectively-materialized-age-plans '^(TestMA3376(PublishedAgeDensity|StoredOrderAndErrors)|TestPrune_(SelectTable|PlanScopeAndValidation|DeletedBucketHistoryIsPruneable|ApplyBatchedFramesMatchReplay|SnapshotSurvivesPruneThenGC)|TestDF100PruneCheckpointCuts|TestDF45ProducerIdentity)$' 9 2
