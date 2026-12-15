#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3664/run.exit)" = 0
p='TestMA3680SignedRawArchive|TestDF106RawFramesExecutedInPlace|TestDF106RawFramesMalformed|TestDF106RawFramesCorruptPiece'
exec env -u ZEROS3_TEST_BIN AUDIT_PINNED_OWNER=df106-107 AUDIT_RACE_TARGETS="^($p)$" AUDIT_EXPECT_RACE_GROUPS=4 bash run-tools/qualify-df103.sh ma3680 bounded-verified-literal-resume "^($p|TestDF45ProducerIdentity)$" 5 1
