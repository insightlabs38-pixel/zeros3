#!/usr/bin/env bash
set -euo pipefail
repo=$1
go=$2
ref=$3
pin=923d85ad260e35c603cdb0a66255267dc7682605
mkdir -p cumulative prior raw
git -C "$repo" archive "$pin" -- '*.go' go.mod | tar -xf - -C cumulative
for a in MA24 MA25;do
 git -C "$repo" show "$ref:testing-harnesses/audits/dot/$a/patches/selected.stack.patch" >"prior/$a.patch"
done
cp ma26_{test,http_test,live_test}.go oracle_test.go cumulative/
export GOMAXPROCS=4
(cd cumulative
 for f in ../prior/{MA24,MA25}.patch ../patches/selected.stack.patch;do
  git apply --check "$f";git apply "$f"
 done
 "$go" test -v -run '^Test(MA26(SnapshotExact|SignedCatalog|JournalExact|LiveAppendReceipt)|SnapshotList_MultipleSnapshotsOrderedByID|SnapshotRestore_DeepVerifyGreenAfterRestore|FB16SignedProjectionReplication|FB02_SnapshotDescribeAndRestoreEquivalence|FB08NativeResumeWaitsForMatchingStream)$' -count=1 -timeout=6m .
) >raw/cumulative.log 2>&1
