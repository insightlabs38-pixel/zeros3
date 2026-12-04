#!/usr/bin/env bash
set -euo pipefail
repo=$(realpath "$1"); go=$(realpath "$2"); audits=$(realpath "$3"); out=$(realpath -m "$4")
pin=923d85ad260e35c603cdb0a66255267dc7682605
here=$(cd "$(dirname "$0")" && pwd)
mkdir -p "$out"
git -C "$repo" worktree add -q --detach "$out/worktree" "$pin"
cd "$out/worktree"
apply(){ git apply --check "$1"; git apply "$1";}
for v in grace topk selectbits rankdense coords cluster mark reuseprobe; do apply "$audits/MA17/patches/$v.patch";done
for v in swap rewrite relayout sched tierplan retire offloaddir; do apply "$audits/MA18/patches/$v.patch";done
for v in policy classify targets range retry acquire url; do apply "$audits/MA19/patches/$v.patch";done
for v in warm prefetch diskname diskscratch packedindex indexlru cohort packedindex-tests indexlru-tests; do apply "$audits/MA20/patches/$v.patch";done
for a in MA21 MA22; do apply "$audits/$a/patches/selected.stack.patch";done
apply "$here/../patches/selected.stack.patch"
cp "$here"/{ma23_test.go,reference_test.go} .
export GOMAXPROCS=4
"$go" test -count=1 -timeout=5m -v -run '^Test(MA23|DF22RemoteOffloadReadRecallCollect|DF23RemoteSpanRaw|Inspect_TwoKeysIdenticalContent_FullySharedElsewhere|BulkUpload_WaitsForTransportToReleaseFrame|BulkReplicate_NewToNewUsesBulkAndCollapsesRequests|BulkSync_UsesBulkAndMatchesV1Stats|FB08NativeResumeWaitsForMatchingStream)' . >"$out/cumulative.log"
