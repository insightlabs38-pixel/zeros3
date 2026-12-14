#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
exec bash run-tools/qualify-df99100.sh ma3324 txn-predecessor-suffix '^(TestMA3324(TailEquivalence|TailScratchPrice|NativeTailReadback)|TestDF56(PanicReleasesSegment|SealWaitsForFrames)|TestDF75(SharedOpenConfirmsInflightUnit|SharedOpenUnconfirmedUnitDegraded|SealSyncFailureBlocksRetirement|WriterSelection)|TestDF45ProducerIdentity)$' 10 2
