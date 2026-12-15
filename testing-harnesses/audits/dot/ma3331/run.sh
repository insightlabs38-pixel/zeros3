#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3326/run.exit)" = 0
exec bash run-tools/qualify-df99100.sh ma3331 bounded-history-purge-witness '^(TestMA3331(PurgeWitnessMatrix|RealWideSparsePrune)|TestDF50(PrecisePurgeOnPrune|ProgramsAcrossPrune)|TestDF100PruneCheckpoint|TestPrune_(SharedAndRestoredRootsStayPinned|ApplyBatchedFramesMatchReplay)|TestDF45ProducerIdentity)$' 8 2
