#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3604/run.exit)" = 0
runtime='TestMA3614PublicLargeVersions|TestCLI_VersionsRestoreGCDoctor_Smoke|TestVersions_FullLifecycleAcrossRestart|TestVersions_DeleteArchivesHistoryGetNotFound'
exec env -u ZEROS3_TEST_BIN AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=4 bash run-tools/qualify-df103.sh ma3614 bounded-large-version-cli-output "^($runtime|TestDF45ProducerIdentity)$" 5 1
