#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3578/run.exit)" = 0
runtime='TestMA3584SignedAssembly|TestDF78(AssemblyCanonical|Prefix|PrefixRaces|ReopenPagedParts)|TestDirectPack_MultipartPartsAndCompleteAreCanonical|TestMultipart_Concurrency_CompleteRacingUploadPartIsRaceFree'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=7 bash run-tools/qualify-df103.sh ma3584 bounded-raw-assembly-slot-scratch "^($runtime|TestDF45ProducerIdentity)$" 8 1
