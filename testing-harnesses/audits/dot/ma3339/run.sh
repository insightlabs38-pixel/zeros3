#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3328/run.exit)" = 0
exec bash run-tools/qualify-df103.sh ma3339 checked-txn-prefilter '^(TestMA3339CandidateAndMemo|TestDF56(RedoLostJournal|TornInflightUnit|SealWaitsForFrames)|TestDF75(SharedOpenConfirmsInflightUnit|SharedOpenUnconfirmedUnitDegraded)|TestDF45ProducerIdentity)$' 7 1
