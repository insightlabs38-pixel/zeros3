set -euo pipefail
checkout=$(realpath "$1")
go=$(realpath "$2")
root=$(realpath "$3")
out=$(realpath "$4")
cd "$checkout"
test "$(git rev-parse HEAD)" = 923d85ad260e35c603cdb0a66255267dc7682605
for a in grace topk selectbits rankdense coords cluster mark reuseprobe;do git apply --check "$root/MA17/patches/$a.patch";git apply "$root/MA17/patches/$a.patch";done
for a in swap rewrite relayout sched tierplan retire offloaddir;do git apply --check "$root/MA18/patches/$a.patch";git apply "$root/MA18/patches/$a.patch";done
GOMAXPROCS=4 "$go" test -count=1 -timeout=4m -v -run '^Test(B4OldReadersSurviveRetirement|DF31(OnlinePlacementLifecycle|SharedOpenerDefersStubs)|TierRebalance_(MixedPacksAreRewritten|WholePackMoveKeepsBytes)|DF23RebalanceRecodeOffload)$' . > "$out/cumulative.log"
