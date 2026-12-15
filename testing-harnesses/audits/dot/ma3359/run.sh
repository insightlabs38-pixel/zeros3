#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3357/run.exit)" = 0
exec bash run-tools/qualify-df103.sh ma3359 shared-aware-bounded-prefetch '^(TestMA3359NativeReadAt|TestDF29LZRCFrameRoundTrip|TestDF42ServedReadsExact|TestDF42PrimedAndResidualFrames|TestDF97BodiesSharedFramesEqualIncumbent|TestDF45ProducerIdentity)$' 6 1
