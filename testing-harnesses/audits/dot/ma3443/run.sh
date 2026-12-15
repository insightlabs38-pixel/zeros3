#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3438/run.exit)" = 0
runtime='TestMA3443(ReadFailure|QuarantineBeforeWrite)|TestDF56(RedoLostJournal|RedoRefusesGap)|TestP1C_RecoveryDropsUnusedAndBadSegments'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=5 bash run-tools/qualify-df103.sh ma3443 bounded-redo-quarantine "^($runtime|TestDF45ProducerIdentity)$" 6 2
