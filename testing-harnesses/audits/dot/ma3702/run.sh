#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3676/run.exit)" = 0
p='TestMA3702(ActualFrames|SignedArchive)|TestDF106FrameOpsSizedExactly|TestDF106RawFramesExecutedInPlace'
exec env -u ZEROS3_TEST_BIN AUDIT_PINNED_OWNER=df106-107 AUDIT_RACE_TARGETS="^($p)$" AUDIT_EXPECT_RACE_GROUPS=4 bash run-tools/qualify-df103.sh ma3702 prefetch-verified-frame-roster "^($p|TestDF45ProducerIdentity)$" 5 2
