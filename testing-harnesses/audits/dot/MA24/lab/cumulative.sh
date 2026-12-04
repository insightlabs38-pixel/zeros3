#!/usr/bin/env bash
set -euo pipefail
repo=$1
go=$2
audits=$3
pin=923d85ad260e35c603cdb0a66255267dc7682605
mkdir -p cumulative logs
git -C "$repo" archive "$pin" -- '*.go' go.mod |tar -xf - -C cumulative
cp final/ma24*test.go cumulative/
export GOMAXPROCS=4 MA24_PROJECT_PATHS="$PWD/project-paths.txt"
(cd cumulative
 for a in MA21 MA22 MA23;do
  git apply --check "$audits/$a/patches/selected.stack.patch"
  git apply "$audits/$a/patches/selected.stack.patch"
 done
 git apply --check ../patches/selected.stack.patch
 git apply ../patches/selected.stack.patch
 "$go" test -count=1 -timeout=5m -v -run '^Test(MA24Projection(Promotion|AuthenticPaths|HashExact)|FB16SignedProjectionReplication|FB16ProjectionRandomized|DryRun_Recursive_SeveralObjectsAndCrossObjectReuse|DryRun_ReadOnly_FullStoreFingerprintUnchanged|MA24AuthorityCounters|BulkUpload_WaitsForTransportToReleaseFrame|BulkReplicate_NewToNewUsesBulkAndCollapsesRequests|BulkSync_UsesBulkAndMatchesV1Stats)$' .
) > logs/cumulative.log 2>&1
