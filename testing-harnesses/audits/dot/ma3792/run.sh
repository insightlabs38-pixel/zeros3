#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3782/run.exit)" = 0
test "$(cat ma3770/run.exit)" = 0
test "$(cat ma3706/run.exit)" = 0
python3 lr934/hydrate.py >&2
p='TestMA3792(StoredWhole|WriteFailure|PressureWheels|Signed)|TestDF107Zip(SeekIntegrity|ConcurrentFirstTouch)'
exec env -u ZEROS3_TEST_BIN AUDIT_PINNED_OWNER=df108-109 AUDIT_RACE_TARGETS="^($p)$" AUDIT_EXPECT_RACE_GROUPS=6 bash run-tools/qualify-df103.sh ma3792 bounded-zip-clip-and-seeker-ownership "^($p|TestDF45ProducerIdentity)$" 7 6
