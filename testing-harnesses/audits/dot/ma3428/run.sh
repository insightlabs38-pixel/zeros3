#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3422/run.exit)" = 0
runtime='TestMA3428FirstRepeatedRow|TestP1C_RecoveryDropsUnusedAndBadSegments|TestP1C_SharedReaderSurvivesSealByOwner|TestDF104SharedUnits|TestDF75SharedViewPartialGroup'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=5 bash run-tools/qualify-df103.sh ma3428 segment-repeat-bit-shortlist "^($runtime|TestDF45ProducerIdentity)$" 6 1
