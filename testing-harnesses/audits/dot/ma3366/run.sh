#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
for s in ma3358 ma3362;do test "$(cat "$s/run.exit")" = 0;done
exec bash run-tools/qualify-df103.sh ma3366 validated-planner-and-prune '^(TestMA3366CombinedLiveAndReplay|TestDF48MemoForgetsPrunedVersions|TestDF50(PrecisePurgeOnPrune|ProgramsAcrossPrune)|TestDF100PruneCheckpoint(Cuts)?|TestPrune_(SharedAndRestoredRootsStayPinned|SnapshotSurvivesPruneThenGC)|TestDF45ProducerIdentity)$' 9 1
