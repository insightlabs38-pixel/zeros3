#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3502/run.exit)" = 0
test "$(cat ma3506/run.exit)" = 0
test "$(cat ma3508/run.exit)" = 0
runtime='TestMA3512(ExactRosterXML|SignedRosterThreshold)|TestListBuckets_EmptyNonEmptyOrder|TestVHost_ListBucketsStillWorksOnBareHost|TestDF68(ResponseTypesMatchEncodingXML|ISO8601)'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=6 bash run-tools/qualify-df103.sh ma3512 wide-roster-unlock-and-direct-xml "^($runtime|TestDF45ProducerIdentity)$" 7 1
