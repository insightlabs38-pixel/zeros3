#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
exec env AUDIT_PINNED_OWNER=df104-105 bash run-tools/qualify-df103.sh ma3385 empty-bulk-negotiate '^(TestMA3385WarmNegotiations|TestBulkNegotiate_(MatchesV1ForEveryPhysicalState|SplitsLargeSetsAndStaysReadOnly)|TestBulkSync_(UsesBulkAndMatchesV1Stats|ChunkChangedAfterScanIsNeverSent)|TestBulkReplicate_InterruptedTransferResumesThroughNegotiation|TestDF86DirSyncWindowsMatchPerFile|TestDF45ProducerIdentity)$' 8 1
