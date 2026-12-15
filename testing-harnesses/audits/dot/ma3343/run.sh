#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3329/run.exit)" = 0
exec bash run-tools/qualify-df103.sh ma3343 streamed-prune-and-idle-memo '^(TestMA3343(FrameParity|ErrorAfterCommit)|TestDF100PruneCheckpoint(Cuts)?|TestDF50PrecisePurgeOnPrune|TestDF48MemoForgetsPrunedVersions|TestPrune_(ApplyBatchedFramesMatchReplay|CrashBoundaries|SnapshotSurvivesPruneThenGC)|TestDF45ProducerIdentity)$' 10 2
