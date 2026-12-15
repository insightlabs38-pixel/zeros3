#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
for m in ma3680 ma3702 ma3690 ma3698 ma3706;do test "$(cat "$m/run.exit")" = 0;done
python3 lr934/hydrate.py >&2
p='TestMA3680SignedRawArchive|TestMA3702(ActualFrames|SignedArchive)|TestMA3690SignedArchive|TestMA3706(StoredWhole|WriteFailure)|TestDF107ZipSeekIntegrity|TestDF106RawFramesExecutedInPlace'
exec env -u ZEROS3_TEST_BIN AUDIT_PINNED_OWNER=df106-107 AUDIT_RACE_TARGETS="^($p)$" AUDIT_EXPECT_RACE_GROUPS=8 AUDIT_RECEIPT_PATTERN='MA\(3680\|3702\|3690\|3706\) exact' bash run-tools/qualify-df103.sh ma3712 qualified-reconstruction-composition "^($p|TestDF45ProducerIdentity)$" 9 7
