#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3576/run.exit)" = 0
runtime='TestMA3580SignedReplacement|TestDF78(AssemblyCanonical|Prefix|PrefixRaces|ReopenPagedParts)|TestMultipart_Crash_G2_ReplacePartThenRestartThenComplete|TestMultipart_Concurrency_CompleteRacingUploadPartIsRaceFree|TestMultipart_HappyPath_TwoParts_GetHeadRangeCopy'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=8 bash run-tools/qualify-df103.sh ma3580 bounded-prefix-worker-pack-scratch "^($runtime|TestDF45ProducerIdentity)$" 9 1
