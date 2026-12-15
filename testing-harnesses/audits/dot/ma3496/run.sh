#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3492/run.exit)" = 0
runtime='TestMA3496(CleanCountPriceSigned|PieceBoundaryCosts)|TestAuthorityPlannerReusesPlansAndReverts|TestAuthorityPlanCacheNeverHidesPhysicalCorruption|TestDF29LZRCFrameRoundTrip'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=5 bash run-tools/qualify-df103.sh ma3496 counted-delta-admission-price "^($runtime|TestDF45ProducerIdentity)$" 6 1
