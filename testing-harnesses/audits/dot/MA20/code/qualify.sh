set -euo pipefail
root=$(realpath "$1")
go=$(realpath "$2")
patchdir=$(realpath "$3")
out=$(realpath "$4")
cd "$root"
test "$(git rev-parse HEAD)" = 923d85ad260e35c603cdb0a66255267dc7682605
df22='DF22(RemoteOffloadReadRecallCollect|RemoteMultipartAndCredentials|RemoteRetireThroughGC|NativeWindowFallsBackPerObject)'
df23='DF23(DiskCacheEviction|DiskCacheRestart|ColdManifestsSeparate|NativeColdRoundTrip|NativeRemoteSpans|NativeFeatureGate|RebalanceRecodeOffload|RemoteSpanBlocked|RemoteSpanRaw)'
df31='DF31(OnlinePlacementLifecycle|RemoteCompaction|SharedOpenerDefersStubs|OffloadCuts)'
tier='TierRebalance_(MixedPacksAreRewritten|WholePackMoveKeepsBytes|HistoryPruneChangesTargets|DriftAndDuplicatesConverge|MultipartRootsStaySafe)'
mask="^Test($df22|$df23|$df31|$tier)$"
export GOMAXPROCS=4
"$go" test -count=1 -timeout=5m -v -run "$mask" . > "$out/base.log"
for arm in warm prefetch diskname diskscratch packedindex packedindex-tests indexlru indexlru-tests cohort; do
 git apply --check "$patchdir/$arm.patch"
 git apply "$patchdir/$arm.patch"
done
"$go" test -count=1 -timeout=5m -v -run "$mask" . > "$out/stack.log"
"$go" test -race -count=2 -timeout=5m -v -run '^Test(DF22RemoteOffloadReadRecallCollect|DF23(DiskCacheRestart|DiskCacheEviction|RemoteSpanRaw|NativeRemoteSpans)|DF31(SharedOpenerDefersStubs|OnlinePlacementLifecycle)|TierRebalance_MixedPacksAreRewritten)$' . > "$out/race.log"
