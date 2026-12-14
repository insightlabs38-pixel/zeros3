#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3315/run.exit)" = 0
exec bash run-tools/qualify-df99100.sh ma3321 absent-history-prune-memo '^(TestMA3321(NilMemoCheckpoint|ResidentMemo)|TestDF100PruneCheckpointCuts|TestDF50PrecisePurgeOnPrune|TestPrune_(ApplyBatchedFramesMatchReplay|ExclusiveStoreOwnership|SnapshotSurvivesPruneThenGC)|TestDF45ProducerIdentity)$' 8 2
