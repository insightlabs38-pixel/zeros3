#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3397/run.exit)" = 0
test "$(git hash-object ma3408/generate.py)" = bc41de661a708bd60d8611aa4ae59fecc0237e1b
runtime='TestMA3408NegotiationWire|TestBulkFraming_(RejectsMalformedFrames|BoundaryBatchesParse)|TestBulkNegotiate_(MatchesV1ForEveryPhysicalState|SplitsLargeSetsAndStaysReadOnly)|TestBulkFetch_(SendsOnlyLogicalBytesFromAnyRepresentation|ServerSideFailures|ClientRejectsDishonestResponses)|TestFB02_BulkRequiresSignedPayload'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=9 bash run-tools/qualify-df103.sh ma3408 compact-bulk-server "^($runtime|TestDF45ProducerIdentity)$" 10 1
