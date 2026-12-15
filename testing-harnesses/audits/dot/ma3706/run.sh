#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3694/run.exit)" = 0
python3 lr934/hydrate.py >&2
p='TestMA3706(StoredWhole|WriteFailure)|TestDF107ZipSeekIntegrity|TestDF107ZipConcurrentFirstTouch'
exec env -u ZEROS3_TEST_BIN AUDIT_PINNED_OWNER=df106-107 AUDIT_RACE_TARGETS="^($p)$" AUDIT_EXPECT_RACE_GROUPS=4 bash run-tools/qualify-df103.sh ma3706 bounded-stored-zip-read-ahead "^($p|TestDF45ProducerIdentity)$" 5 3
