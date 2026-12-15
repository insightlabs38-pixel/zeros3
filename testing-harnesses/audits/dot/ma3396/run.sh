#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3389/run.exit)" = 0
exec env AUDIT_PINNED_OWNER=df104-105 bash run-tools/qualify-df103.sh ma3396 shared-covered-journal-tail '^(TestMA3396SignedTail|TestDF104SharedUnits|TestDF75SharedOpenConfirmsInflightUnit|TestDF75SharedOpenUnconfirmedUnitDegraded|TestDF75SharedViewPartialGroup|TestDF45ProducerIdentity)$' 6 1
