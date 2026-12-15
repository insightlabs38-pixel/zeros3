#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3414/run.exit)" = 0
python3 ma3419/prepare.py
runtime='TestMA3419(SubmissionBoundaries|EarlyFollowerAfterDurability)|TestDF105(OrderedPublication|ImportFaults|KillDuringImports)|TestDF75SharedViewPartialGroup|TestDF86DirSyncSharedFailureFallsBackPerFile|TestBulkSync_UsesBulkAndMatchesV1Stats'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=8 bash run-tools/qualify-df103.sh ma3419 completed-durable-followers "^($runtime|TestDF45ProducerIdentity)$" 9 2
