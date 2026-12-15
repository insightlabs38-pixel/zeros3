#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3406/run.exit)" = 0
runtime='TestMA3411QuietAfterBusy|TestDF104(DebtCheckpoint|DebtCheckpointCuts)|TestNamespaceConsolidationFailureKeepsState|TestNamespaceCloseDuringConsolidation'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=5 bash run-tools/qualify-df103.sh ma3411 busy-checkpoint-debt "^($runtime|TestDF45ProducerIdentity)$" 6 1
