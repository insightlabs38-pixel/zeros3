#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3332/run.exit)" = 0
exec bash run-tools/qualify-df99100.sh ma3333 ordered-prune-prefix-plan '^(TestMA3333OrderedBroadPrune|TestDF100PruneCheckpoint(Cuts)?|TestPrune_(SelectTable|PlanScopeAndValidation|DeletedBucketHistoryIsPruneable|ApplyBatchedFramesMatchReplay|SnapshotSurvivesPruneThenGC)|TestDF45ProducerIdentity)$' 9 1
