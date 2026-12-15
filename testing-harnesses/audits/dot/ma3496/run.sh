#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3492/run.exit)" = 0
runtime='TestMA3496CleanCountPriceSigned|TestAuthorityPlannerReusesPlansAndReverts|TestAuthorityPlanCacheNeverHidesPhysicalCorruption|TestDF29LZRCFrameRoundTrip'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=4 bash run-tools/qualify-df103.sh ma3496 counted-delta-admission-price "^($runtime|TestDF45ProducerIdentity)$" 5 1
