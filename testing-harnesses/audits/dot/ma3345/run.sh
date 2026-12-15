#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
exec bash run-tools/qualify-df103.sh ma3345 prune-fully-protected '^(TestMA3345(ProtectedSelector|ProtectedApply)|TestPrune_(ApplyBatchedFramesMatchReplay|CrashBoundaries|SnapshotSurvivesPruneThenGC)|TestDF45ProducerIdentity)$' 6 2
