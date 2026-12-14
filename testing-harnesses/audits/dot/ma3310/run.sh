#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3301/run.exit)" = 0
test "$(cat ma3305/run.exit)" = 0
exec bash run-tools/qualify-df99100.sh ma3310 bounded-online-epoch '^(TestMA3310EpochSignedFirstPart|TestDF49Graph(MatchesFullScan|TransientRoots|ConcurrentWrites)|TestDF48MemoMarkMatchesFullScan|TestGC_AbortedMultipartBecomesCollectible|TestTierRebalance_MultipartRootsStaySafe|TestDF45ProducerIdentity)$' 8 1
