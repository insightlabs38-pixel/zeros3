#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3672/run.exit)" = 0
python3 lr934/hydrate.py >&2
p='TestMA3698(StoredWhole|WriteFailure|SignedArchive)|TestDF107ZipSeekIntegrity'
exec env -u ZEROS3_TEST_BIN AUDIT_PINNED_OWNER=df106-107 AUDIT_RACE_TARGETS="^($p)$" AUDIT_EXPECT_RACE_GROUPS=4 bash run-tools/qualify-df103.sh ma3698 bounded-stored-zip-copies "^($p|TestDF45ProducerIdentity)$" 5 4
