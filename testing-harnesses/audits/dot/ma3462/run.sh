#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3433/run.exit)" = 0
test "$(cat ma3443/run.exit)" = 0
test "$(cat ma3457/run.exit)" = 0
python3 ma3462/prepare.py
runtime='TestMA3462(RedoPreflightBoundary|ReadFailure|QuarantineBeforeWrite|NativeSignedLostSuffix)|TestDF56(RedoLostJournal|RedoRefusesGap)|TestDF104SharedUnits|TestDF105(KillDuringImports|OrderedPublication)'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=9 bash run-tools/qualify-df103.sh ma3462 portable-owner-redo-portfolio "^($runtime|TestDF45ProducerIdentity)$" 10 4
