set -euo pipefail
repo=$1
go=$2
dir=$(cd "$(dirname "$0")" && pwd)
cd "$repo"
pin=923d85ad260e35c603cdb0a66255267dc7682605
test "$(git rev-parse HEAD)" = "$pin"
b4='B4(OpGateWaitsForEarlierOperations|PinTableCondemnReviveHold|OnlineReclaimsDeadData|DeadDigestReusedDuringPass|InFlightPutAcrossPass|OldReadersSurviveRetirement|CrashCutsRecover|WriterExclusion|SharedReaderProcessDefersUnlink|CancelledPass|ConcurrentWorkloadDuringPasses|ServeMaintenanceWorkflow|AuthorityClosuresSurvivePasses)'
b5='B5(RecordBlocksFlag|BlockedRoundTrip|DictionaryCopy|FeatureGate|EncodeBlockedRule|ReconRelayout|OnlineRelayoutUnderLoad|CrashCutsRecover|RevertAllKeepsPackFeature|RepeatedSpanAdmits|RepeatedSpanAdmitsAuthority)'
fb='FB03_(MaintModel|IdleStoreRunsNoMark|IdleRecheckHorizon|PackFDCacheRetirement)|FB05(StageCheckpointCancelsLargePack|RewriteBudgetRetiresDeadSeparately|MultipartExpiryScopeAndRetry|RawCompressionAdmission)|FB10PartPageReplayAndReconciliation'
p3='P3_(RepackPipelineWritesIdenticalPacks|RepackCrashPointsWithPipelinedStaging)'
mask="^Test($b4|$b5|$fb|$p3)$"
export GOMAXPROCS=4
"$go" test -count=1 -run "$mask" -timeout=4m -v . > "$dir/base.log"
for arm in grace topk selectbits rankdense coords cluster mark reuseprobe; do
    git apply --check "$dir/../patches/$arm.patch"
    git apply "$dir/../patches/$arm.patch"
done
cp "$dir/grace_test.go" ma17_grace_test.go
"$go" test -count=1 -run "^Test(MA17Grace.*|${mask#^Test(}" -timeout=4m -v . > "$dir/stack.log"
"$go" test -race -count=2 -run '^Test(MA17Grace.*|B4(OpGateWaitsForEarlierOperations|InFlightPutAcrossPass|OldReadersSurviveRetirement|CancelledPass)|B5ReconRelayout|FB03_IdleStoreRunsNoMark|FB05RewriteBudgetRetiresDeadSeparately|FB10PartPageReplayAndReconciliation)$' -timeout=4m -v . > "$dir/race.log"
