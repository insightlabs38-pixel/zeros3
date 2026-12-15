#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3417/run.exit)" = 0
runtime='TestMA3421(CanonicalIdentity|RealGraphs)|TestDF48Memo(MarkMatchesFullScan|DamageDetectedWithinRotation)|TestDF82GraphConcurrentAuthority'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=5 bash run-tools/qualify-df103.sh ma3421 stack-representation-identity "^($runtime|TestDF45ProducerIdentity)$" 6 2
