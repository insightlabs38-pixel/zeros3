#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3754/run.exit)" = 0
python3 lr934/hydrate.py >&2
p='TestMA3770PressureWheels|TestDF107Zip(SeekIntegrity|ConcurrentFirstTouch)'
exec env -u ZEROS3_TEST_BIN AUDIT_PINNED_OWNER=df106-107 AUDIT_RACE_TARGETS="^($p)$" AUDIT_EXPECT_RACE_GROUPS=3 bash run-tools/qualify-df103.sh ma3770 bounded-orphan-zip-seek-units "^($p|TestDF45ProducerIdentity)$" 4 2
