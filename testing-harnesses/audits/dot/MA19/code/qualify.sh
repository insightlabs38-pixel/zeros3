set -euo pipefail
root=$(realpath "$1")
go=$(realpath "$2")
patchdir=$(realpath "$3")
out=$(realpath "$4")
cd "$root"
test "$(git rev-parse HEAD)" = 923d85ad260e35c603cdb0a66255267dc7682605
tier='TierPolicy_(DeletedBucketHistoryKeepsPolicy|HottestReferenceWins|MalformedFileOnlyBlocksAdministration|MutationNeedsExclusiveStore|Persistence|RuleResolution)|TierRebalance_(CLI|DriftAndDuplicatesConverge|DryRunThenApplyOnLooseChunks|HistoryPruneChangesTargets|MinMisplacedDefersCostlyRewrites|MixedPacksAreRewritten|MultipartRootsStaySafe|SharedCheckpointBlocksStayHot|WholePackMoveKeepsBytes|WholeMoveCrashConverges)'
remote='DF22Remote(OffloadReadRecallCollect|MultipartAndCredentials|RetireThroughGC)|DF23(DiskCacheEviction|DiskCacheRestart|NativeRemoteSpans|RebalanceRecodeOffload|RemoteSpanBlocked|RemoteSpanRaw)|DF31(OnlinePlacementLifecycle|SharedOpenerDefersStubs|RemoteCompaction)'
mask="^Test($tier|$remote)$"
export GOMAXPROCS=4
"$go" test -count=1 -timeout=5m -v -run "$mask" . > "$out/base.log"
for arm in policy classify targets range retry acquire url; do
 git apply --check "$patchdir/$arm.patch"
 git apply "$patchdir/$arm.patch"
done
"$go" test -count=1 -timeout=5m -v -run "$mask" . > "$out/stack.log"
"$go" test -race -count=2 -timeout=5m -v -run '^Test(TierPolicy_(RuleResolution|HottestReferenceWins)|TierRebalance_(MixedPacksAreRewritten|WholePackMoveKeepsBytes)|DF22RemoteOffloadReadRecallCollect|DF23(DiskCacheRestart|RemoteSpanRaw)|DF31SharedOpenerDefersStubs)$' . > "$out/race.log"
