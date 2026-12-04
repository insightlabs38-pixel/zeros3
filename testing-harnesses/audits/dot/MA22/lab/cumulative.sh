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
apply "$audits/MA21/patches/selected.stack.patch"
apply "$here/../patches/selected.stack.patch"
cp "$here"/{ma22_test.go,reference_test.go,dense_test.go,roots_extra_test.go} .
export GOMAXPROCS=4
"$go" test -count=1 -timeout=5m -v -run '^Test(MA22|DF22RemoteOffloadReadRecallCollect|DF23RemoteSpanRaw|Inspect_(SnapshotPinnedSharing_SurvivesLiveDeletion|TwoKeysIdenticalContent_FullySharedElsewhere)|FB08NativeResumeWaitsForMatchingStream)' . >"$out/cumulative.log"
