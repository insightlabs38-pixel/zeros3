#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3453/run.exit)" = 0
runtime='TestMA3463(SignedBounds|AggregateError)|TestBulkFraming_RejectsMalformedFrames|TestBulkFetch_ClientRejectsDishonestResponses|TestBulkUpload_(FailuresPublishNoPartialBatchAndNeverCommit|NearByteLimit)|TestBulkReplicate_InterruptedTransferResumesThroughNegotiation|TestBulkRepair_PartialSuccessSurvivesBatchFailure'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=8 bash run-tools/qualify-df103.sh ma3463 bulk-aggregate-scratch "^($runtime|TestDF45ProducerIdentity)$" 9 2
