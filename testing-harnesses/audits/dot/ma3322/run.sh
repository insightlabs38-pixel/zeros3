#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3316/run.exit)" = 0
exec bash run-tools/qualify-df99100.sh ma3322 streamed-typed-prune-frames '^(TestMA3322(FrameParity|ErrorAfterCommit)|TestDF100PruneCheckpoint(Cuts)?|TestPrune_(ApplyBatchedFramesMatchReplay|ReplayRejectsMalformedAndToleratesAbsent|CrashBoundaries|SnapshotSurvivesPruneThenGC)|TestDF48MemoForgetsPrunedVersions|TestDF45ProducerIdentity)$' 10 2
