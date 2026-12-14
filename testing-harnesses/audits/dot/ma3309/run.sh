#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3307/run.exit)" = 0
exec bash run-tools/qualify-df99100.sh ma3309 borrowed-snapshot-page-buffer '^(TestMA3309(BoundedExactPageCompare|AtomicWriterCut)|TestDF100(PagedPublishWriters|SnapshotCodecMatchesJSON|RestoreCommitWitness)|TestDF89SnapshotMemoRereadsPages|TestDF45ProducerIdentity)$' 7 2
