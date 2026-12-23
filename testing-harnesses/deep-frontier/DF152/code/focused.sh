#!/bin/bash
# focused.sh OUT: DF152's focused selection on the package in the current directory, both storage modes, four lanes; test binary $BIN
o=$1; mkdir -p $o
cat > $o/lanes <<'L'
a ^TestDF(152|137|132)
b ^(TestDF138|TestDF139(Lifecycle|CombinedForms)|TestDF85(SmallPackMerge|MergeRunSelection|CrashCuts)|TestDF46(Families|SelectKeep|PackLead|ColdLayoutDeterministic)|TestDF45ProducerIdentity)
c ^(TestDF24PlanCache(Exact|ApplyEquivalent|Incremental)|TestDF24IncrementalLifecycle|TestDF17(SurvivorShadow|DefaultPlanUnchanged)|TestB6(ClosureIncremental|JointMoveOnly|JointSelection|HistoryApplyConverges|DeterministicPlan|OracleGap)|TestDF95ReadModelExact)
d ^(TestDF101(PackedPiecesLifecycle|LooseChunksPacked)|TestDF72(DefaultPassCompressesRawPacks|CompressCrashCuts|CompressNearFullDisk)|TestDF83(Pass|CompressOnlyPassYieldsToForeground)|TestB5(ReconRelayout|CrashCutsRecover)|TestDF27(OnlineOptimizeChurn|Lifecycle)|TestDF129(Lifecycle|PendingWrites))
L
for m in 0 1; do while read -r l p; do echo "$m $l $p"; done < $o/lanes; done | xargs -P4 -L1 bash -c 'v=; [ $0 = 1 ] && v=1; s=$(date +%s); env ${v:+ZEROS3_G1_RETIRE_ALL=1} timeout 1200 $BIN -test.run "$2" -test.v > '$o'/$1-$0.txt 2>&1; echo "mode=$0 lane=$1 exit=$? $(($(date +%s)-s)) s pass=$(grep -c "^--- PASS" '$o'/$1-$0.txt) skip=$(grep -c "^--- SKIP" '$o'/$1-$0.txt) fail=$(grep -c "^--- FAIL" '$o'/$1-$0.txt)"' > $o/summary; echo DONE >> $o/summary
