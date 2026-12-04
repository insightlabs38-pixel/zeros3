set -euo pipefail
root=$(realpath "$1")
go=$(realpath "$2")
dir=$(cd "$(dirname "$0")" && pwd)
patchdir=${3:-"$dir"}
cd "$root"
test "$(git rev-parse HEAD)" = 923d85ad260e35c603cdb0a66255267dc7682605
b4='B4(OnlineReclaimsDeadData|InFlightPutAcrossPass|OldReadersSurviveRetirement|CrashCutsRecover|ConcurrentWorkloadDuringPasses|AuthorityClosuresSurvivePasses)'
b5='B5(ReconRelayout|OnlineRelayoutUnderLoad)'
grp='B9(OnlineMaintenance|ActiveGroupReclaimed)'
fb='FB03_(IdleStoreRunsNoMark|MaintModel)|FB05(RewriteBudgetRetiresDeadSeparately|RawCompressionAdmission)'
df='DF27(SchedulerRules|Lifecycle|ShutdownDuringSlice|SweepRemoteStaging)|DF31(OnlinePlacementLifecycle|SharedOpenerDefersStubs|OffloadCuts|RemoteCompaction)'
tier='Tier_(CLI|LifecycleCompactMoveReads|MoveExistingTarget|MoveCrashPoints|RepackGCPreserveTiersAndPaths|ColdOnlyStoreMovesToHot|TransferFromColdSource)|TierRebalance_(WholeMoveCrashConverges|WholePackMoveKeepsBytes|DriftAndDuplicatesConverge)'
mask="^Test($b4|$b5|$grp|$fb|$df|$tier)$"
export GOMAXPROCS=4
"$go" test -count=1 -run "$mask" -timeout=5m -v . > "$dir/base.log"
for arm in swap rewrite relayout sched tierplan retire offloaddir; do
    git apply --check "$patchdir/$arm.patch"
    git apply "$patchdir/$arm.patch"
done
"$go" test -count=1 -run "$mask" -timeout=5m -v . > "$dir/stack.log"
"$go" test -race -count=2 -timeout=5m -v -run '^Test(B4(OldReadersSurviveRetirement|InFlightPutAcrossPass)|B5OnlineRelayoutUnderLoad|B9OnlineMaintenance|DF27SchedulerRules|DF31(OnlinePlacementLifecycle|SharedOpenerDefersStubs|RemoteCompaction)|Tier_(MoveExistingTarget|LifecycleCompactMoveReads))$' . > "$dir/race.log"
