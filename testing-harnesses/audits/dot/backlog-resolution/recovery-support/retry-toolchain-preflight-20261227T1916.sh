#!/bin/bash
set -u
# Restore exact fixture prerequisites per FIXTURES-20261227T1348.md and OWNER-DF231.md before replay.
w=/tmp/zs-resume
base=/tmp/zs-base227/zeros3.go
blob=e53ae50caa87e9a1232c86e26fa788751562dcb4
guard="$w/producer_guard227_test.go";helpers="$w/owner_helpers1467_test.go"
tool=/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin
export PATH="$tool:$PATH" GOCACHE="$w/cache" TMPDIR="/workspace/scratch/59970b1bf780/zs-native-stage-tmp"
[[ "$(command -v go)" == "$tool/go" && "$(go version)" == 'go version go1.27.0 linux/amd64' ]] || { echo "Pinned Go preflight failed" >&2;exit 2; }
# Only attempts that exited before toolchain version; preserve all first receipts.
# Each separate qualification uses the same native lock. No active 2440+ jobs repeated.
run(){
 local n=$1 kind=$2 src=$3 hash=$4 regex=$5 outname=$6 g=${7:-$guard}
 local study="$w/studies/$n";local prev="$study/$outname-launch.txt"
 local retry="$outname-resume-toolchain-20261227T1916"
 [[ "$(cat "$prev")" == "Go: Unknown option: version" ]] || { echo "$n original changed; skip";return; }
 [[ ! -e "$study/$retry/qualification.exit" ]] || { echo "$n terminal retry exists";return; }
 mkdir -p "$study/$retry"
 if [[ "$kind" == native ]];then
  flock /tmp/native-stage-0329.lock env PATH="$tool:$PATH" GOCACHE="$GOCACHE" TMPDIR="$TMPDIR" bash "$w/recovery-support/qualify-independent.sh" "$src" "$hash" "$study" "$regex" "$g" "$helpers" "$study/$retry" > "$study/$retry-launch.txt" 2>&1
 else
  flock /tmp/native-stage-0329.lock env PATH="$tool:$PATH" GOCACHE="$GOCACHE" TMPDIR="$TMPDIR" bash "$w/recovery-support/qualify-reference.single-20261226T1617.sh" "$src" "$hash" "$study" "$regex" "$helpers" "$study/$retry" > "$study/$retry-launch.txt" 2>&1
 fi
 printf '%s terminal retry status %s\n' "$n" "$?"
}
run 2423 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogMediaMembership2423$" out
run 2424 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogRealReplicaDeclaration2424$" out
run 2425 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogRealPoolDeclaration2425$" out
run 2426 native /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogNativeArchiveSelection2426$" out "$w/producer_guard235_test.go"
run 2427 native /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogNativeVolumeChecksum2427$" out "$w/producer_guard235_test.go"
run 2428 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogProtectedGenerationPlan2428$" out
run 2429 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogNativeRecentColdStaging2429$" out
run 2430 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogNativeDegradedHelperLatency2430$" out
run 2431 native /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogExactRecoverySettingCompare2431$" out "$w/producer_guard235_test.go"
run 2432 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogRealScopedProtectionSets2432$" out
run 2435 native /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogDirectNativeRepairSlice2435$" out "$w/producer_guard235_test.go"
run 2436 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogNativeLazyVectorDirectory2436$" out
run 2437 native /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogNativeIncrementalArchiveMedia2437$" out "$w/producer_guard235_test.go"
run 2438 native /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogLazyAnchorOccupancy2438$" out "$w/producer_guard235_test.go"
run 2417 native /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 '^TestBacklogSealedJournalParityPolicy2417$' out "$w/producer_guard235_test.go"
run 2439 native /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogCertifiedWorkspaceHolderEpoch2439$" out "$w/producer_guard235_test.go"
