#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3429/run.exit)" = 0
runtime='TestMA3433RedoPreflightBoundary|TestDF56(RedoLostJournal|RedoRefusesGap|SplitReopenSealSyncs)|TestDF104SharedUnits|TestDF105OrderedPublication'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=6 bash run-tools/qualify-df103.sh ma3433 owner-redo-contiguous-preflight "^($runtime|TestDF45ProducerIdentity)$" 7 1
