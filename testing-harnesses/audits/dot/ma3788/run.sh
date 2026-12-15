#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3782/run.exit)" = 0
test "$(cat ma3768/run.exit)" = 0
test "$(cat ma3776/run.exit)" = 0
p='TestMA3788(QuietAndPressure|Signed|Concurrent|Contract|OtherKindPrefix)|TestDF107ZipSeekIntegrity'
exec env -u ZEROS3_TEST_BIN AUDIT_PINNED_OWNER=df108-109 AUDIT_RACE_TARGETS="^($p)$" AUDIT_EXPECT_RACE_GROUPS=6 bash run-tools/qualify-df103.sh ma3788 bounded-root-fifo-portfolio "^($p|TestDF45ProducerIdentity)$" 7 5
