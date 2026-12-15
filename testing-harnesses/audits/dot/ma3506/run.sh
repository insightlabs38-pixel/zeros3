#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
test "$(cat ma3500/run.exit)" = 0
runtime='TestMA3506SignedRosterThreshold|TestListBuckets_EmptyNonEmptyOrder|TestVHost_ListBucketsStillWorksOnBareHost'
exec env AUDIT_PINNED_OWNER=df104-105 AUDIT_RACE_TARGETS="^($runtime)$" AUDIT_EXPECT_RACE_GROUPS=3 bash run-tools/qualify-df103.sh ma3506 wide-bucket-roster-unlock "^($runtime|TestDF45ProducerIdentity)$" 4 1
