#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3456/run.exit)" = 0
runtime='TestMA3475ColdStagedDistinctData|TestFB08Native(ControlSignedAndBounded|StreamKeepsVerifiedPrefix|ResumeWaitsForMatchingStream|StreamRejectsMalformedFrames|WireSelection)'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=6 bash run-tools/qualify-df103.sh ma3475 native-signed-decoded-scratch "^($runtime|TestDF45ProducerIdentity)$" 7 1
