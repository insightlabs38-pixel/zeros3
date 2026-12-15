#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3530/run.exit)" = 0
test "$(cat ma3533/run.exit)" = 0
runtime='TestMA3536(BoundedDurableExpiry|CancelBetweenCommittedGroups)|TestFB05MultipartExpiryScopeAndRetry'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=3 bash run-tools/qualify-df103.sh ma3536 expiry-abort-groups "^($runtime|TestDF45ProducerIdentity)$" 4 1
