#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3317/run.exit)" = 0
exec bash run-tools/qualify-df99100.sh ma3325 rightsize-df99-signing-scratch '^(TestMA3325SigningFrameEdges|TestDF99AuthorityBatch(Equivalent|PartialFailure|LostReply|Protocol)|TestDF99AuthorityPartitionMixed|TestDF45ProducerIdentity)$' 7 1
