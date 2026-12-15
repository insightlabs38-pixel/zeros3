#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
for n in 3580 3584 3586;do test "$(cat ma$n/run.exit)" = 0;done
bash ma3434/prepare.sh && bash ma3446/prepare.sh
export MA3598_curl="$PWD/ma3434/fixture" MA3598_cmake="$PWD/ma3446/fixture"
runtime='TestMA3598PackedReleaseExact|TestDF78(AssemblyCanonical|PrefixRaces|ReopenPagedParts)|TestMultipart_(Concurrency_CompleteRacingUploadPartIsRaceFree|HappyPath_TwoParts_GetHeadRangeCopy)'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=6 bash run-tools/qualify-df103.sh ma3598 bounded-prefix-and-raw-assembly-scratch "^($runtime|TestDF45ProducerIdentity)$" 7 1
