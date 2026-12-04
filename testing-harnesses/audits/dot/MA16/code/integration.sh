#!/usr/bin/env bash
set -euo pipefail
repo=$(realpath "$1"); go=$(realpath "$2"); work=$(realpath -m "$3")
here=$(cd "$(dirname "$0")" && pwd)
pin=923d85ad260e35c603cdb0a66255267dc7682605
export GOMAXPROCS=4
pattern='^Test(MA16|Pack_(PhysicalMatrix|MixedManifestSpansLooseAndPacked|CompactPreservesLogicalState|PlanBatchesBoundaries|CompactIsDeterministicAndRepeatedHashesPackOnce|DryRunAndZeroCandidatesWriteNothing|StoreFormatVersionGate|CompactRefusesWhileStoreInUse|UnpublishedArtifactsIgnored|StatsAndVerifyReportPhysicalLayout|CompactCrashPoints|LogicalFeaturesOverPackedStore)|DirectPack_(BuilderEmitsSpecPackBytes|BuilderAbortRemovesStaging|RecordOrderFollowsObjectAndRepeatsWriteOnce|TailBelowMinimumStaysLoose|MultiplePacksAndPackSizes|MultipartPartsAndCompleteAreCanonical|AdaptiveCompressionOptionStillValidPackV1)|C13PresetPack|DF23(NativeColdRoundTrip|NativeFeatureGate|ColdManifestsSeparate)|DF20RepackMinBenefit|P3_RepackPipelineWritesIdenticalPacks|FB05StageCheckpointCancelsLargePack|P1B_MediumPack_(SameManifestAsLoose|DedupAndRevisions|MultipartPartsAndCompletion))'
mkdir -p "$work"
git -C "$repo" worktree add -q --detach "$work/engine" "$pin"
cd "$work/engine"; cp "$here"/ma16{,_retained}_test.go .
for side in base stack;do
 if [[ "$side" == stack ]]; then
  for p in "$here"/../patches/*.patch;do
   if [[ "$p" == */windowreuse.patch && ${MA16_PICK_REUSE:-1} != 1 ]]; then continue; fi
   if [[ "$p" == */indexstream.patch && ${MA16_PICK_INDEXFIT:-0} == 1 ]]; then p="$here/../alternatives/indexfit.patch"; fi
   git apply --check "$p";git apply "$p"
  done
 fi
 {
  "$go" version
  sha256sum zeros3.go
  "$go" test -c -o "$work/suite.test" .
  "$work/suite.test" -test.v -test.timeout=5m -test.run "$pattern"
 } > "$work/$side.log" 2>&1
done
"$go" test -race -count=2 -timeout=4m -v -run '^Test(MA16(Parallel|Index)|FB05StageCheckpointCancelsLargePack|P3_RepackPipelineWritesIdenticalPacks)$' . > "$work/race.log" 2>&1
