#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3608/run.exit)" = 0
runtime='TestMA3632WideSignedSnapshot|TestDF78PrefixRaces|TestMultipart_(HappyPath_TwoParts_GetHeadRangeCopy|Concurrency_CompleteRacingUploadPartIsRaceFree|Crash_G2_ReplacePartThenRestartThenComplete)'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=5 bash run-tools/qualify-df103.sh ma3632 bounded-wide-multipart-completion "^($runtime|TestDF45ProducerIdentity)$" 6 1
