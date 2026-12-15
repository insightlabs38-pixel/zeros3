#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3423/run.exit)" = 0
runtime='TestMA3430TwoSegmentRoster|TestDF104SharedUnits|TestDF56RedoLostJournal|TestDF75SharedOpenConfirmsInflightUnit|TestDF75SharedOpenUnconfirmedUnitDegraded|TestDF75SharedViewPartialGroup'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=6 bash run-tools/qualify-df103.sh ma3430 first-owned-unit-roster "^($runtime|TestDF45ProducerIdentity)$" 7 1
