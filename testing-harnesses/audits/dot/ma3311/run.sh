#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3308/run.exit)" = 0
# The exact inherited oracle emits its previous MA3308 label twice.
# Retain the tested source and reuse its receipts rather than rerun it.
export AUDIT_RECEIPT_PATTERN='MA3308 exact variant=.* stale ring matrix'
exec bash run-tools/qualify-df99100.sh ma3311 compact-authority-recent '^(TestMA3311RecentStaleMatrix|TestDF99AuthorityBatch(Equivalent|PartialFailure|LostReply)|TestDF99LookaheadAdmission|TestDF99AuthorityPartition(Mixed|ConflictAndFailure)|TestDF45ProducerIdentity)$' 8 2
