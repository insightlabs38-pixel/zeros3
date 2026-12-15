#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3392/run.exit)" = 0
test "$(cat ma3411/run.exit)" = 0
test "$(cat ma3402/run.exit)" = 0
python3 ma3415/prepare.py
runtime='TestMA3415(DefaultMultipartDebt|QuietAfterBusy|UnavailableCheckpointSource)|TestDF104(DebtCheckpoint|DebtCheckpointCuts)|TestNamespaceConsolidationFailureKeepsState|TestNamespaceCloseDuringConsolidation|TestFB10PartPageReplayAndReconciliation'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=8 bash run-tools/qualify-df103.sh ma3415 checkpoint-debt-and-readable-source "^($runtime|TestDF45ProducerIdentity)$" 9 3
