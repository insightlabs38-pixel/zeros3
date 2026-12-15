#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3443/run.exit)" = 0
test "$(cat ma3447/run.exit)" = 0
runtime='TestMA3451(ReadFailure|QuarantineBeforeWrite|DenseAndSmallFallback)|TestDF56(RedoLostJournal|RedoRefusesGap)|TestP1C_RecoveryDropsUnusedAndBadSegments'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=6 bash run-tools/qualify-df103.sh ma3451 large-sparse-redo-quarantine "^($runtime|TestDF45ProducerIdentity)$" 7 3
