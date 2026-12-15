#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3385/run.exit)" = 0
test "$(cat ma3390/run.exit)" = 0
test "$(cat ma3390/pricing.exit)" = 0
python3 ma3403/prepare.py
runtime='TestMA3403(NegotiationWire|BulkWriter)|TestBulkNegotiate_MatchesV1ForEveryPhysicalState|TestBulkSync_UsesBulkAndMatchesV1Stats|TestBulkReplicate_InterruptedTransferResumesThroughNegotiation|TestBulkFetch_SendsOnlyLogicalBytesFromAnyRepresentation|TestDF86DirSyncWindowsMatchPerFile'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=7 bash run-tools/qualify-df103.sh ma3403 compact-binary-sync "^($runtime|TestDF45ProducerIdentity)$" 8 2
