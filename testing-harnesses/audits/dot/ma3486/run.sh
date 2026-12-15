#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3465/run.exit)" = 0
test "$(cat ma3475/run.exit)" = 0
runtime='TestMA3486IndependentSignedStreams|TestFB08Native(ControlSignedAndBounded|StreamKeepsVerifiedPrefix|ResumeWaitsForMatchingStream|StreamRejectsMalformedFrames|WireSelection)'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=6 bash run-tools/qualify-df103.sh ma3486 native-signed-wire-and-decoded-scratch "^($runtime|TestDF45ProducerIdentity)$" 7 1
