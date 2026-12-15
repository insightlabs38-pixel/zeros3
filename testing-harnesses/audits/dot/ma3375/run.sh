#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat lr915/run.exit)" = 0
exec bash run-tools/qualify-df103.sh ma3375 guarded-repeat-prefix-cdc '^(TestMA3375(CutContinuation|SignedFreshChunks)|TestP1A_(CDCBoundaryMatchesReference|PipelinedIngestMatchesSerial|PipelinedIngestReadErrorAndCleanup)|TestCDC_V1GoldenBoundaries|TestDF45ProducerIdentity)$' 7 2
