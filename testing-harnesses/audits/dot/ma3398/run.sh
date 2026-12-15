#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3384/run.exit)" = 0
exec env AUDIT_PINNED_OWNER=df104-105 bash run-tools/qualify-df103.sh ma3398 owned-auth-import-components '^(TestMA3398SegmentOwnership|TestDF105(ImportOneBarrier|OrderedPublication|ImportFaults|KillDuringImports)|TestBulkUpload_FailuresPublishNoPartialBatchAndNeverCommit|TestCASBatch_BulkUploadPublishesFullBatchesOnly|TestDF45ProducerIdentity)$' 8 1
