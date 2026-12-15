#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
for n in 3536 3552 3554;do test "$(cat "ma$n/run.exit")" = 0;done
runtime='TestMA3562(IdleProbeAndTail|BoundedDurableExpiry|CancelBetweenCommittedGroups)|TestFB05MultipartExpiryScopeAndRetry'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=4 bash run-tools/qualify-df103.sh ma3562 bounded-oldest-grouped-expiry "^($runtime|TestDF45ProducerIdentity)$" 5 3
