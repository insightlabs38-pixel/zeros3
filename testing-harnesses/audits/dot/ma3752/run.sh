#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3722/run.exit)" = 0
p='TestMA3752(QuietAndPressure|Signed)|TestB8CanonicalCrossFormat|TestDF107ZipSeekIntegrity'
exec env -u ZEROS3_TEST_BIN AUDIT_PINNED_OWNER=df106-107 AUDIT_RACE_TARGETS="^($p)$" AUDIT_EXPECT_RACE_GROUPS=4 bash run-tools/qualify-df103.sh ma3752 bounded-root-cache-tickets "^($p|TestDF45ProducerIdentity)$" 5 2
