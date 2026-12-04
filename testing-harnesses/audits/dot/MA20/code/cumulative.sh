set -euo pipefail
checkout=$(realpath "$1")
go=$(realpath "$2")
root=$(realpath "$3")
out=$(realpath "$4")
cd "$checkout"
test "$(git rev-parse HEAD)" = 923d85ad260e35c603cdb0a66255267dc7682605
for arm in grace topk selectbits rankdense coords cluster mark reuseprobe;do git apply --check "$root/MA17/patches/$arm.patch";git apply "$root/MA17/patches/$arm.patch";done
for arm in swap rewrite relayout sched tierplan retire offloaddir;do git apply --check "$root/MA18/patches/$arm.patch";git apply "$root/MA18/patches/$arm.patch";done
for arm in policy classify targets range retry acquire url;do git apply --check "$root/MA19/patches/$arm.patch";git apply "$root/MA19/patches/$arm.patch";done
GOMAXPROCS=4 "$go" test -count=1 -timeout=4m -v -run '^Test(DF22RemoteOffloadReadRecallCollect|DF23(DiskCacheRestart|NativeRemoteSpans|RemoteSpanRaw|RebalanceRecodeOffload)|DF31(OnlinePlacementLifecycle|SharedOpenerDefersStubs)|B4OldReadersSurviveRetirement)$' . > "$out/cumulative.log"
