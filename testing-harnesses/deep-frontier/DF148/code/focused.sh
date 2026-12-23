#!/bin/sh
# The focused set of DF148: its own cases, DF140's, and the named neighbours whose paths changed (chunk membership, handoff and
# protection of volumes). usage: focused.sh TEST_BINARY OUTDIR [normal|retire]; DF148_OLD_ENGINE names a binary of the pin.
cd "$(dirname "$0")/../../../.." || exit 1
[ "$3" = retire ] && export ZEROS3_G1_RETIRE_ALL=1
mkdir -p "$2"; rc=0; pids=
i=0; for re in 'TestDF140VolumeDifferential|TestDF148ExtentsDifferential|FuzzDF140Decoders' \
  'TestDF140(TreeCanonical|RunFitsAChunk|ShrinkExpandReadsZeros|VolumeLifetimeRules|VolumeCrashCuts|DamageFailsClosed|FeatureFence|ImportExport|VolumeBundle|GraphFollowsVolumes|ReclaimIsExact)|TestDF148(ReadsFirstFormat|OldEngineVolume|GraphAndDamage|WriteOverDamage|ImportObject|Compact)' \
  'TestDF140(OnlineMaintenance|RepairVolumeFromPeer|UnderOptimizer|ManagedBackupCarriesVolumes|CLI)|TestDF143(HandoffCarriesVolumes|ProtectionRebuildsVolumes)|TestDF93ReachabilityMatchesOracle|TestDF93ReachabilityQueryDirect|TestInspect_ObjectUniqueInStore_SolelyReachable|TestInspect_SnapshotPinnedSharing_SurvivesLiveDeletion|TestDF16FeatureFence'; do
  i=$((i+1)); "$1" -test.v -test.timeout 10m -test.run "^($re)\$" > "$2/lane$i" 2>&1 & pids="$pids $!"
done
for p in $pids; do wait $p || rc=1; done
grep -hE '^(--- |FAIL|panic)' "$2"/lane? | sort; echo "exit $rc"; exit $rc
