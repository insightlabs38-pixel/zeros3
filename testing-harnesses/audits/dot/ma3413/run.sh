#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3403/run.exit)" = 0
test "$(cat ma3408/run.exit)" = 0
python3 ma3413/prepare.py
runtime='TestMA3413(WarmNegotiations|BulkWriter|NegotiationWire)|TestBulkNegotiate_MatchesV1ForEveryPhysicalState|TestDF86DirSyncWindowsMatchPerFile|TestDF88DirSyncUploadFailureAccounting|TestBulkReplicate_InterruptedTransferResumesThroughNegotiation'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=7 bash run-tools/qualify-df103.sh ma3413 compact-sync-bulk-roundtrip "^($runtime|TestDF45ProducerIdentity)$" 8 3
