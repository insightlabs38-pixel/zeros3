#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
accept='TestMA3684(ProjectionOracle|PersistedVersion|SignedRetainedDescribe|Precedence|DecoderErrors)|TestVersions_FullLifecycleAcrossRestart|TestCLI_VersionsRestoreGCDoctor_Smoke'
exec env -u ZEROS3_TEST_BIN AUDIT_PINNED_OWNER=df106-107 AUDIT_RACE_TARGETS="^($accept)$" AUDIT_EXPECT_RACE_GROUPS=7 bash run-tools/qualify-df103.sh ma3684 guarded-retained-version-point-projection "^($accept|TestDF45ProducerIdentity)$" 8 5
