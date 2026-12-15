#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3588/run.exit)" = 0
runtime='TestMA3592DetachedActualMarkers|TestListMultipartUploads_(Delimiter_(UnicodeAndRepeatedSlashes|MultiCharacter)|Pagination_(CommonPrefixBoundary|MarkerNearCommonPrefixBoundary|SameKeyBehindGroup|RestartStableOrdering)|XMLSpecialCharactersAndLongKeys|ReadOnly_NoStorageMutation)|TestListParts_Pagination_OverwrittenPartNoDuplicate'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=10 bash run-tools/qualify-df103.sh ma3592 bounded-detached-multipart-pages "^($runtime|TestDF45ProducerIdentity)$" 11 1
