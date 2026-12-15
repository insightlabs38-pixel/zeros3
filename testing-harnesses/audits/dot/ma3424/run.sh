#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3396/run.exit)" = 0
test "$(cat ma3416/run.exit)" = 0
python3 ma3424/prepare.py
runtime='TestMA3424(SignedTail|WindowFrames)|TestDF104SharedUnits|TestDF75SharedOpenConfirmsInflightUnit|TestDF75SharedOpenUnconfirmedUnitDegraded|TestDF75SharedViewPartialGroup'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=6 bash run-tools/qualify-df103.sh ma3424 shared-reopen-read-allocation "^($runtime|TestDF45ProducerIdentity)$" 7 2
