#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
exec env AUDIT_PINNED_OWNER=df104-105 bash run-tools/qualify-df103.sh ma3394 checkpoint-readable-journal '^(TestMA3394UnavailableCheckpointSource|TestDF104(DebtCheckpoint|DebtCheckpointCuts)|TestDF105(ImportFaults|OrderedPublication)|TestFB10PartPageReplayAndReconciliation|TestDF45ProducerIdentity)$' 7 1
