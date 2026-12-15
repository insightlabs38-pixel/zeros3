#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
exec bash run-tools/qualify-df103.sh ma3381 bulk-negotiate-compact-reply '^(TestMA3381NegotiationWire|TestBulkFraming_(RejectsMalformedFrames|BoundaryBatchesParse)|TestBulkNegotiate_(MatchesV1ForEveryPhysicalState|SplitsLargeSetsAndStaysReadOnly)|TestBulkFetch_(SendsOnlyLogicalBytesFromAnyRepresentation|ServerSideFailures|ClientRejectsDishonestResponses)|TestFB02_BulkRequiresSignedPayload|TestDF45ProducerIdentity)$' 10 1
