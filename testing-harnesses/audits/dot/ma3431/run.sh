#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3427/run.exit)" = 0
runtime='TestMA3431SignedBinaryIdentity|TestBulkFraming_(RejectsMalformedFrames|BoundaryBatchesParse)|TestBulkFetch_(ClientRejectsDishonestResponses|SendsOnlyLogicalBytesFromAnyRepresentation)|TestBulkUpload_FailuresPublishNoPartialBatchAndNeverCommit|TestBulkReplicate_NewToNewUsesBulkAndCollapsesRequests|TestBulkRepair_PartialSuccessSurvivesBatchFailure|TestBulkNegotiate_MatchesV1ForEveryPhysicalState'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=9 bash run-tools/qualify-df103.sh ma3431 bulk-binary-identity-read-scratch "^($runtime|TestDF45ProducerIdentity)$" 10 1
