set -euo pipefail
root=$(realpath "$1")
go=$(realpath "$2")
ma17patches=$(realpath "$3")
dir=$(cd "$(dirname "$0")" && pwd)
cd "$root"
test "$(git rev-parse HEAD)" = 923d85ad260e35c603cdb0a66255267dc7682605
for arm in grace topk selectbits rankdense coords cluster mark reuseprobe; do
    git apply --check "$ma17patches/$arm.patch"
    git apply "$ma17patches/$arm.patch"
done
cp "$ma17patches/../code/grace_test.go" ma17_grace_test.go
GOMAXPROCS=4 "$go" test -count=1 -timeout=4m -v -run '^Test(MA17Grace.*|B4(OldReadersSurviveRetirement|InFlightPutAcrossPass)|B5(ReconRelayout|OnlineRelayoutUnderLoad)|B9OnlineMaintenance|DF27SchedulerRules|DF31SharedOpenerDefersStubs|FB05RewriteBudgetRetiresDeadSeparately)$' . > "$dir/cumulative.log"
