#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3308/run.exit)" = 0
exec bash run-tools/qualify-df99100.sh ma3311 compact-authority-recent '^(TestMA3311RecentStaleMatrix|TestDF99AuthorityBatch(Equivalent|PartialFailure|LostReply)|TestDF99LookaheadAdmission|TestDF99AuthorityPartition(Mixed|ConflictAndFailure)|TestDF45ProducerIdentity)$' 8 1
