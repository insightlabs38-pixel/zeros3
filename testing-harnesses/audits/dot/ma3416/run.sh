#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3412/run.exit)" = 0
runtime='TestMA3416WindowFrames|TestDF104SharedUnits|TestDF75SharedOpenConfirmsInflightUnit|TestDF75SharedOpenUnconfirmedUnitDegraded|TestDF75SharedViewPartialGroup'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=5 bash run-tools/qualify-df103.sh ma3416 compact-verified-unit-storage "^($runtime|TestDF45ProducerIdentity)$" 6 1
