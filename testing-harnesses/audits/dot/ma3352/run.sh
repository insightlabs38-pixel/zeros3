#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
exec bash run-tools/qualify-df103.sh ma3352 scan-only-buffered-journal '^(TestMA3352ScanOnlyControls|TestJournal_(MultiFrameReplay|PutObjectRootReplay)|TestCrash_JournalReplay_HistoryRecordTypesDeterministic|TestDF100PruneCheckpointCuts|TestDF45ProducerIdentity)$' 6 1
