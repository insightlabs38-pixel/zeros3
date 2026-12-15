#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3455/run.exit)" = 0
runtime='TestMA3465NativeWireScratch|TestFB08Native(ControlSignedAndBounded|StreamKeepsVerifiedPrefix|ResumeWaitsForMatchingStream|StreamRejectsMalformedFrames|WireSelection)'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=6 bash run-tools/qualify-df103.sh ma3465 native-signed-wire-scratch "^($runtime|TestDF45ProducerIdentity)$" 7 1
