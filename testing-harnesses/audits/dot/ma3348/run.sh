#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3344/run.exit)" = 0
exec bash run-tools/qualify-df103.sh ma3348 bounded-prefetch-jobs '^(TestMA3348NativeReadAt|TestDF29LZRCFrameRoundTrip|TestDF42ServedReadsExact|TestDF42PrimedAndResidualFrames|TestDF97BodiesSharedFramesEqualIncumbent|TestDF45ProducerIdentity)$' 6 1
