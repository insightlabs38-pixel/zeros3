#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3498/run.exit)" = 0
runtime='TestMA3502(ExactRosterXML|SignedRosterReopens)|TestListBuckets_EmptyNonEmptyOrder|TestVHost_ListBucketsStillWorksOnBareHost|TestDF68(ResponseTypesMatchEncodingXML|ISO8601)'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=6 bash run-tools/qualify-df103.sh ma3502 bucket-roster-direct-xml "^($runtime|TestDF45ProducerIdentity)$" 7 1
