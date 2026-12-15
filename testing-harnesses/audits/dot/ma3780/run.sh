#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3764/run.exit)" = 0
export MA3780_ROOT="$PWD" ZEROS3_NS_PAGE_CACHE_MIB=0
p='TestMA3780Open|TestNamespaceCheckpoint(MatchesHistoryMultipartAndTail|RejectsInvalidFramesAndPrefix|CompactHistoryAndLegacyFallback)|TestDF100PruneCheckpoint(Cuts)?'
exec env -u ZEROS3_TEST_BIN AUDIT_PINNED_OWNER=df106-107 AUDIT_RACE_TARGETS="^($p)$" AUDIT_EXPECT_RACE_GROUPS=6 bash run-tools/qualify-df103.sh ma3780 zero-cache-one-read-checkpoint "^($p|TestDF45ProducerIdentity)$" 7 1
