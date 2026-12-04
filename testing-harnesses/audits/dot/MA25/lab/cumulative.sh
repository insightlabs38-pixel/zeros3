#!/usr/bin/env bash
set -euo pipefail
repo=$1
go=$2
ref=$3
p=923d85ad260e35c603cdb0a66255267dc7682605
mkdir -p cumulative cumulative-patches raw
git -C "$repo" archive "$p" -- '*.go' go.mod | tar -xf - -C cumulative
for a in MA23 MA24;do
 git -C "$repo" show "$ref:testing-harnesses/audits/dot/$a/patches/selected.stack.patch" >"cumulative-patches/$a.patch"
done
cp ma25_test.go ma25_native_test.go ma25_oracle_test.go cumulative/
export GOMAXPROCS=4
(cd cumulative
 for p in ../cumulative-patches/{MA23,MA24}.patch ../patches/selected.stack.patch; do
  git apply --check "$p"
  git apply "$p"
 done
 "$go" test -count=1 -timeout=5m -v -run '^Test(MA25NativeWindows|MA25ExactSnapshot|MA25AWSSizeExact|MA25ExactProjectionJoin|FB16SignedProjectionReplication|FB08NativeResumeWaitsForMatchingStream|BulkUpload_WaitsForTransportToReleaseFrame|BulkReplicate_NewToNewUsesBulkAndCollapsesRequests)$' .
) >raw/cumulative.log 2>&1
