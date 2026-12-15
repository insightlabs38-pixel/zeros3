#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3386/run.exit)" = 0
exec env AUDIT_PINNED_OWNER=df104-105 bash run-tools/qualify-df103.sh ma3392 multipart-journal-debt '^(TestMA3392DefaultMultipartDebt|TestDF104(DebtCheckpoint|DebtCheckpointCuts|ScanSnapshotTables)|TestFB10PartPageReplayAndReconciliation|TestDF45ProducerIdentity)$' 6 1
