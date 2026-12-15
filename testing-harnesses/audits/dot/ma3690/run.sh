#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3668/run.exit)" = 0
p='TestMA3690SignedArchive|TestDF107ZipSeekIntegrity|TestDF107ZipDeclaredSizeHint|TestDF107ZipConcurrentFirstTouch'
exec env -u ZEROS3_TEST_BIN AUDIT_PINNED_OWNER=df106-107 AUDIT_RACE_TARGETS="^($p)$" AUDIT_EXPECT_RACE_GROUPS=4 bash run-tools/qualify-df103.sh ma3690 bounded-whole-zip-replay-buffers "^($p|TestDF45ProducerIdentity)$" 5 1
