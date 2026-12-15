#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3452/run.exit)" = 0
runtime='TestMA3457NativeSignedLostSuffix|TestDF56(RedoLostJournal|RedoRefusesGap|SplitReopenSealSyncs)|TestDF105OrderedPublication|TestDF75SealSyncFailureBlocksRetirement'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=6 bash run-tools/qualify-df103.sh ma3457 owner-redo-checked-reservation "^($runtime|TestDF45ProducerIdentity)$" 7 1
