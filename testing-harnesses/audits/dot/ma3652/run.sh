#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3640/run.exit)" = 0
runtime='TestMA3652(PublicLargeVersions|AllEscapes)|TestCLI_VersionsRestoreGCDoctor_Smoke|TestVersions_FullLifecycleAcrossRestart'
exec env -u ZEROS3_TEST_BIN AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=4 bash run-tools/qualify-df103.sh ma3652 bounded-history-direct-json "^($runtime|TestDF45ProducerIdentity)$" 5 2
