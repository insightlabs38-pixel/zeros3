#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3636/run.exit)" = 0
runtime='TestMA3648ExactRetireSides|TestDF50PrecisePurgeOnPrune|TestPrune_(SharedAndRestoredRootsStayPinned|SnapshotSurvivesPruneThenGC|ReplayRejectsMalformedAndToleratesAbsent|ApplyBatchedFramesMatchReplay)'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=6 bash run-tools/qualify-df103.sh ma3648 bounded-prune-retired-digest-split "^($runtime|TestDF45ProducerIdentity)$" 7 1
