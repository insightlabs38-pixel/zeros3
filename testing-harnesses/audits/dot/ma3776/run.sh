#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3752/run.exit)" = 0
test "$(cat ma3744/run.exit)" = 0
p='TestMA3776(QuietAndPressure|Signed|Concurrent|Contract)|TestDF107ZipSeekIntegrity'
exec env -u ZEROS3_TEST_BIN AUDIT_PINNED_OWNER=df106-107 AUDIT_RACE_TARGETS="^($p)$" AUDIT_EXPECT_RACE_GROUPS=5 bash run-tools/qualify-df103.sh ma3776 inplace-bounded-root-tickets "^($p|TestDF45ProducerIdentity)$" 6 4
