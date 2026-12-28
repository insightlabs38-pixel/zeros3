#!/usr/bin/env bash
# Resume only interrupted work after confirming the old root is not running.
# All studies independent; no cumulative application.
set -euo pipefail
cd /tmp/zs-resume
export PATH="/workspace/scratch/59970b1bf780/zs-dot.xdz0Ui/toolchain/go/bin:$PATH"
export GOCACHE=/tmp/zs-resume/cache TMPDIR=/workspace/scratch/59970b1bf780/zs-native-stage-tmp
source=/tmp/zs-base235/zeros3.go
blob=1baf52aba7b0f17a40d9b176629462465becff13
test "$(git hash-object "$source")" = "$blob"
# Use a single active native worker. Do not launch if its lease is held.
# FD9 remains held throughout; never reacquire this same inode in a child.
exec 9>/tmp/native-stage-0329.lock
flock -n 9 || { echo "Existing native worker owns lock, do not duplicate"; exit 0; }
if test -f studies/2932/restore.py; then python studies/2932/restore.py /workspace/scratch/59970b1bf780; fi
if test -f studies/2943/restore.py; then python studies/2943/restore.py /workspace/scratch/59970b1bf780; fi
if test -f studies/2953/restore.py; then python studies/2953/restore.py /workspace/scratch/59970b1bf780; fi
if test -f studies/2962/restore.py; then python studies/2962/restore.py /workspace/scratch/59970b1bf780; fi
if test -f studies/2967/restore.py; then python studies/2967/restore.py /workspace/scratch/59970b1bf780; fi
if test -f studies/2974/restore.py; then python studies/2974/restore.py /workspace/scratch/59970b1bf780; fi
if test -f studies/2981/restore.py; then python studies/2981/restore.py /workspace/scratch/59970b1bf780; fi
if test -f studies/2987/restore.py; then python studies/2987/restore.py /workspace/scratch/59970b1bf780; fi
if test -f studies/2992/restore.py; then python studies/2992/restore.py /workspace/scratch/59970b1bf780; fi
if test -f studies/3007/restore.py; then python studies/3007/restore.py /workspace/scratch/59970b1bf780; fi
if test -f studies/3013/restore.py; then python studies/3013/restore.py /workspace/scratch/59970b1bf780; fi
if test -f studies/3018/restore.py; then python studies/3018/restore.py /workspace/scratch/59970b1bf780; python studies/3018/restore-oracle.py studies/3016/out/result.json; fi
if test -f studies/3022/restore.py; then python studies/3022/restore.py /workspace/scratch/59970b1bf780; fi
if test -f studies/3027/restore.py; then python studies/3027/restore.py /workspace/scratch/59970b1bf780; fi
if test -f studies/3034/restore.py; then python studies/3034/restore.py /workspace/scratch/59970b1bf780; fi
if test -f studies/3039/restore.py; then python studies/3039/restore.py /workspace/scratch/59970b1bf780; fi
if test -f studies/3044/restore.py; then python studies/3044/restore.py /workspace/scratch/59970b1bf780; fi
if test -f studies/3050/restore.py; then python studies/3050/restore.py /workspace/scratch/59970b1bf780; fi
if test -f studies/3057/restore.py; then python studies/3057/restore.py /workspace/scratch/59970b1bf780; fi
if test -f recovery-support/restore-cog3062.sh; then bash recovery-support/restore-cog3062.sh; fi
if test -f recovery-support/restore-cog3067.sh; then bash recovery-support/restore-cog3067.sh; fi
if test -f recovery-support/restore-tiff-layout3076.sh; then bash recovery-support/restore-tiff-layout3076.sh; fi
if test -f recovery-support/restore-largegeneric3079.sh; then bash recovery-support/restore-largegeneric3079.sh; fi
if test -f recovery-support/restore-largehistory3090.sh; then bash recovery-support/restore-largehistory3090.sh; fi
if test -f recovery-support/restore-tiledb-mixedhistory3127.sh; then bash recovery-support/restore-tiledb-mixedhistory3127.sh; fi
if test -f recovery-support/restore-geotiff3092.sh; then bash recovery-support/restore-geotiff3092.sh; fi
if test -f recovery-support/restore-cog-history3110.sh; then bash recovery-support/restore-cog-history3110.sh; fi
if test -f recovery-support/restore-file-reference3138.sh; then bash recovery-support/restore-file-reference3138.sh; fi
if test -f recovery-support/restore-geoparquet3118.sh; then bash recovery-support/restore-geoparquet3118.sh; fi
if test -f recovery-support/restore-parquet-cdc3132.sh; then bash recovery-support/restore-parquet-cdc3132.sh; fi
if test -f recovery-support/restore-geodim3122.sh; then bash recovery-support/restore-geodim3122.sh; fi
if test -f recovery-support/restore-tiff-float3097.sh; then bash recovery-support/restore-tiff-float3097.sh; fi
if test -f recovery-support/restore-tiff-nodata3114.sh; then bash recovery-support/restore-tiff-nodata3114.sh; fi
if test -f recovery-support/restore-libtiff3099.sh; then bash recovery-support/restore-libtiff3099.sh; fi
if test -f recovery-support/restore-largecog3084.sh; then bash recovery-support/restore-largecog3084.sh; fi
run(){
 local n=$1 kind=$2 re=$3
 local dir=studies/$n
 if test -f "$dir/out/qualification.exit"; then
  echo "Study $n already has terminal receipt $(cat "$dir/out/qualification.exit"); preserve, no repeat"; return
 fi
 # Explicit nonzero stage exit is a retained terminal attempt even when
 # qualify-independent exited before writing its overall qualification receipt.
 # Retry only as an explicitly corrected new study, never overwrite evidence.
 for phase in build panel producer-update race-build race; do
  if test -f "$dir/out/$phase.exit" && test "$(cat "$dir/out/$phase.exit")" != 0; then
   echo "Study $n terminal phase $phase=$(cat "$dir/out/$phase.exit"); preserve, no repeat"; return
  fi
 done
 # Preserve incomplete output rather than overwrite it.
 if test -d "$dir/out"; then mv "$dir/out" "$dir/out-interrupted-$(date -u +%Y%m%dT%H%M%S)"; fi
 if test "$kind" = native; then
  bash recovery-support/qualify-independent.sh "$source" "$blob" "$dir" "$re" producer_guard235_test.go owner_helpers1467_test.go "$dir/out" || true
 else
  bash recovery-support/qualify-reference.single-20261226T1617.sh "$source" "$blob" "$dir" "$re" owner_helpers1467_test.go "$dir/out" || true
 fi
}
run 2657 native '^TestBacklogSelectedIndexLifetime2657$'
run 2658 ref '^TestBacklogNativeNegativePair2658$'
if ! test -f studies/2659/out/qualification.exit && { ! test -s /workspace/scratch/59970b1bf780/zs-old-df235-2659 || ! sha256sum -c studies/2659/predecessor.sha256 >/dev/null; }; then
 go build -o /workspace/scratch/59970b1bf780/zs-old-df235-2659 "$source" >studies/2659/predecessor-build.txt 2>&1
 sha256sum /workspace/scratch/59970b1bf780/zs-old-df235-2659 >studies/2659/predecessor.sha256
fi
run 2659 native '^TestBacklogNativeCRCSeal2659$'
run 2660 ref '^TestBacklogFailedSharedTarget2660$'
run 2661 ref '^TestBacklogSparseResidualPrograms2661$'
run 2663 ref '^TestBacklogProgramBudget2663$'
run 2664 ref '^TestBacklogNativeNegativePair2664$'
run 2666 ref '^TestBacklogPairPriceFactoring2666$'
if ! test -f studies/2665/out/qualification.exit; then
 (
  srcdir=/workspace/scratch/59970b1bf780/zs-2659-src
  mkdir -p "$srcdir"
  if ! test -s "$srcdir/zeros3.go"; then
   cp "$source" "$srcdir/zeros3.go"
   (cd "$srcdir" && patch -p1 < /tmp/zs-resume/studies/2659/out/candidate.patch)
  fi
  test "$(git hash-object "$srcdir/zeros3.go")" = bad317ee6563df8bdf1fcd8676fee1bda48708b5
  test "$(sha256sum "$srcdir/zeros3.go" | cut -d' ' -f1)" = 60b375c78234740e315304d99b5e253f81a565de9a18a26725dda55677469476
  source="$srcdir/zeros3.go"
  blob=bad317ee6563df8bdf1fcd8676fee1bda48708b5
  run 2665 ref '^TestBacklogNativeCRCSealMixed2665$|^TestBacklogNativeCRCFolded2665$'
 )
fi
run 2667 native '^TestBacklogFailedSharedTarget2667$'
run 2668 ref '^TestBacklogSparseResidualPrograms2668$'
run 2669 ref '^TestBacklogProgramBudget2669$'
run 2670 ref '^TestBacklogMultiDictionaryCold2670$'
run 2671 ref '^TestBacklogGraphCheckpointEconomics2671$'
run 2672 ref '^TestBacklogGraphRewrite2672$'
run 2673 native '^TestBacklogSparseResidualPrograms2673$'
run 2674 ref '^TestBacklogGraphCheckpointEconomics2674$'
run 2675 ref '^TestBacklogGraphRewrite2675$'
run 2676 ref '^TestBacklogMultiDictionaryCold2676$'
run 2677 ref '^TestBacklogMemoPruneHandoff2677$'
run 2678 ref '^TestBacklogProgramAgeCost2678$'
run 2679 ref '^TestBacklogLoosePresenceBatch2679$'
run 2680 ref '^TestBacklogGraphRewrite2680$'
run 2681 native '^TestBacklogMultiDictionaryCold2681$'
run 2682 ref '^TestBacklogProgramAgeCost2682$'
run 2683 ref '^TestBacklogLoosePresenceBatch2683$'
run 2684 native '^TestBacklogMemoPruneHandoff2684$|^TestBacklogMemoCaptureFence2684$'
run 2685 ref '^TestBacklogGraphRewrite2685$'
run 2686 ref '^TestBacklogUnrelatedAuthorityCache2686$'
if test "$(cat studies/2681/out/qualification.exit)" = 0 && ! test -f studies/2687/out/qualification.exit; then
 (
  src=/workspace/scratch/59970b1bf780/zs-2681-src
  mkdir -p "$src"
  if ! test -s "$src/zeros3.go"; then
   cp "$source" "$src/zeros3.go"
   (cd "$src" && patch -p1 </tmp/zs-resume/studies/2681/out/candidate.patch)
  fi
  source="$src/zeros3.go"; blob=$(cat studies/2681/out/final-engine.txt)
  test "$(git hash-object "$source")" = "$blob"
  run 2687 ref '^TestBacklogMultiDictionaryCold2687$'
 )
fi
run 2689 ref '^TestBacklogNativeListTimestampParallel2689$'
run 2690 ref '^TestBacklogOrdinaryRecoveryProjection2690$'
run 2692 native '^TestBacklogNativePackWindowFD2692$'
run 2693 native '^TestBacklogGraphRewrite2693$|^TestBacklogGraphRewrite2694$'
run 2694 ref '^TestBacklogUnrelatedAuthorityCache2694$'
run 2695 native '^TestBacklogNativeListTimestampAdmission2695$'
run 2696 ref '^TestBacklogOrdinaryRecoveryProjection2696$'
run 2697 ref '^TestBacklogActiveTailPersistent2697$'
run 2698 ref '^TestBacklogSignedWindowFD2698$'
if test "$(cat studies/2692/out/qualification.exit)" = 0 && ! test -f studies/2699/out/qualification.exit; then
 (
  src=/workspace/scratch/59970b1bf780/zs-2692-src
  mkdir -p "$src"
  if ! test -s "$src/zeros3.go"; then
   cp "$source" "$src/zeros3.go"
   (cd "$src" && patch -p1 </tmp/zs-resume/studies/2692/out/candidate.patch)
  fi
  source="$src/zeros3.go"; blob=$(cat studies/2692/out/final-engine.txt)
  test "$(git hash-object "$source")" = "$blob"
  run 2699 ref '^TestBacklogSignedWindowFD2698$'
 )
fi
run 2700 ref '^TestBacklogRawReachManifest2700$'
run 2701 ref '^TestBacklogSealedUnitEconomics2701$'
run 2702 ref '^TestBacklogGraphRewrite2702$'
if ! test -f studies/2703/out/qualification.exit; then
 oldsrc=/workspace/scratch/59970b1bf780/zs-df70-source/zeros3.go
 test "$(git hash-object "$oldsrc")" = a2b111ec6ad8a5fc1159ccddfa8a67953e6ed8c3
 if ! test -s /workspace/scratch/59970b1bf780/zs-old-df70-2703 || ! sha256sum -c studies/2703/old-binary.sha256 >/dev/null; then
  go version >studies/2703/old-go-version.txt
  GOTOOLCHAIN=local GOPROXY=off GOMAXPROCS=2 GOGC=35 go build -o /workspace/scratch/59970b1bf780/zs-old-df70-2703 "$oldsrc" >studies/2703/old-build.txt 2>&1
  sha256sum /workspace/scratch/59970b1bf780/zs-old-df70-2703 >studies/2703/old-binary.sha256
  echo 0 >studies/2703/old-build.exit
 fi
 run 2703 ref '^TestBacklogManifestUpgradeReference2703$'
fi
run 2705 native '^TestBacklogOrdinaryRecoveryProjection2705$'
run 2706 ref '^TestBacklogActiveTailPersistent2706$'
run 2707 ref '^TestBacklogPresetFixedBias2707$'
# 2708 terminal build.exit=1, preserved; corrected 2714 below.
run 2709 ref '^TestBacklogSealedUnitEconomics2709$'
run 2710 native '^TestBacklogGraphRewrite2710$|^TestBacklogGraphRewrite2711$|^TestBacklogEarlyGraphHotRepeat2710$'
run 2711 native '^TestBacklogNativeManifestUpgrade2711$'
# 2712 terminal build.exit=1, preserved; 2723 corrected below.
run 2713 ref '^TestBacklogTailMultiPack2713$'
run 2714 native '^TestBacklogNativeRawReachManifest2708$|^TestBacklogNativeRawReachLegacy2708$'
run 2715 ref '^TestBacklogManifestLocality2715$'
run 2717 ref '^TestBacklogPresetRepeat2717$'
run 2718 ref '^TestBacklogRemoteContinuousRate2718$'
run 2719 ref '^TestBacklogAnchorMemo2719$'
if ! test -f studies/2720/out/qualification.exit; then
 (
 srcdir=/workspace/scratch/59970b1bf780/zs-2720-reference
 if ! test -s "$srcdir/zeros3.go";then python3 studies/2720/build.py "$source" "$srcdir";fi
 sha256sum -c studies/2720/reference.sha256 >/dev/null
 source="$srcdir/zeros3.go"
 blob="$(cat studies/2720/reference.blob)"
 run 2720 ref '^TestBacklogGraphPaired2720$'
 )
fi

run 2721 native '^TestBacklogDisabledDemote2721$'
if ! test -f studies/2723/out/qualification.exit; then
 bin=/workspace/scratch/59970b1bf780/zs-old-df235-2659
 if ! test -x "$bin"; then gzip -dc "$bin.gz" >"$bin"; chmod 755 "$bin"; fi
 sha256sum -c studies/2659/predecessor.sha256 >/dev/null
 run 2723 native '^TestBacklogJ1MultipartFeatures2712$'
fi
run 2724 ref '^TestBacklogTailLevel2724$'
run 2725 native '^TestBacklogNativeManifestUpgrade2711$'
if ! test -f studies/2726/out/qualification.exit; then
 bin=/workspace/scratch/59970b1bf780/zs-old-df235-2659
 if ! test -x "$bin"; then gzip -dc "$bin.gz" >"$bin"; chmod 755 "$bin"; fi
 sha256sum -c studies/2659/predecessor.sha256 >/dev/null
 run 2726 native '^TestBacklogJ1MultipartFeatures2712$'
fi
# Only on actual recovery after acquiring the serial lease: compile these
# independent same-owner test-only references once, execute fresh processes.
# Existing terminal outputs are preserved; fallback individual on build error.
for id in 2727 2728 2729 2731 2733; do
 d="studies/$id/out"
 if test -d "$d" && ! compgen -G "$d/*.exit" >/dev/null;then
  mv "$d" "$d-interrupted-$(date -u +%Y%m%dT%H%M%S)"
 fi
done
bash recovery-support/qualify-reference-batch.sh "$source" "$blob" owner_helpers1467_test.go recovery-support/reference-group-df235-20261228T0656.tsv reference-group-df235-0656 || true
run 2727 ref '^TestBacklogManifestStage2727$'
run 2728 ref '^TestBacklogPresetNativeRepack2728$'
run 2729 ref '^TestBacklogRemoteWindowRate2729$'
run 2731 ref '^TestBacklogDemoteCost2731$'
run 2733 ref '^TestBacklogCheckpointRoute2733$'
run 2735 ref '^TestBacklogTailRetireFrozen2735$'
if ! test -f studies/2736/out/qualification.exit; then
 modelDir=/workspace/scratch/59970b1bf780/zs-pythia2736
 if ! test -s "$modelDir/early-a.safetensors" || ! test -s "$modelDir/late-b.safetensors";then
  python3 studies/2736/acquire.py studies/2736/pinned-tensors.json "$modelDir"
 fi
 python3 - "$modelDir" <<'PY'
import pathlib,json,hashlib,sys
root=pathlib.Path(sys.argv[1])
for x in json.load(open('studies/2736/receipts.json')):
 p=root/x['file'];assert p.stat().st_size==x['bytes'] and hashlib.sha256(p.read_bytes()).hexdigest()==x['sha256']
PY
 run 2736 native '^TestBacklogNativeModelScope2736$'
fi
run 2737 ref '^TestBacklogReorderedModelFamily2737$'
run 2738 native '^TestBacklogManifestDiagnostic2738$'
if ! test -f studies/2739/out/qualification.exit; then
 (
 srcdir=/workspace/scratch/59970b1bf780/zs-2739-reference
 if ! test -s "$srcdir/zeros3.go";then python3 studies/2739/build.py "$source" "$srcdir";fi
 sha256sum -c studies/2739/reference.sha256 >/dev/null
 source="$srcdir/zeros3.go"
 blob="$(cat studies/2739/reference.blob)"
 run 2739 ref '^TestBacklogStageNoWrite2739$'
 )
fi
run 2741 ref '^TestBacklogCheckpointRoute2741$'
run 2742 native '^TestBacklogNativeModelScope2736$'
if ! test -f studies/2743/out/qualification.exit; then
 (
 srcdir=/workspace/scratch/59970b1bf780/zs-2743-reference
 if ! test -s "$srcdir/zeros3.go";then python3 studies/2743/build.py "$source" "$srcdir";fi
 sha256sum -c studies/2743/reference.sha256 >/dev/null
 source="$srcdir/zeros3.go"
 blob="$(cat studies/2743/reference.blob)"
 run 2743 ref '^TestBacklogNativeTailPrototype2743$|^TestBacklogNativeTailStore2743$'
 )
fi
if ! test -f studies/2745/out/qualification.exit; then
 (
 srcdir=/workspace/scratch/59970b1bf780/zs-2745-reference
 if ! test -s "$srcdir/zeros3.go";then python3 studies/2745/build.py "$source" "$srcdir";fi
 sha256sum -c studies/2745/reference.sha256 >/dev/null
 source="$srcdir/zeros3.go"
 blob="$(cat studies/2745/reference.blob)"
 run 2745 ref '^TestBacklogReorderedPlanner2745$'
 )
fi
run 2748 native '^TestBacklogVolumeLayerRange2748$'
if ! test -f studies/2750/out/qualification.exit; then
 (
 srcdir=/workspace/scratch/59970b1bf780/zs-2739-reference
 if ! test -s "$srcdir/zeros3.go";then python3 studies/2739/build.py "$source" "$srcdir";fi
 sha256sum -c studies/2739/reference.sha256 >/dev/null
 source="$srcdir/zeros3.go"
 blob="$(cat studies/2739/reference.blob)"
 run 2750 ref '^TestBacklogCarryStageNoWrite2750$'
 )
fi
run 2751 ref '^TestBacklogCompactHashRoute2751$'
if ! test -f studies/2755/out/qualification.exit; then
 (
 parent=/workspace/scratch/59970b1bf780/zs-2743-reference
 srcdir=/workspace/scratch/59970b1bf780/zs-2755-reference
 if ! test -s "$parent/zeros3.go";then python3 studies/2743/build.py "$source" "$parent";fi
 sha256sum -c studies/2743/reference.sha256 >/dev/null
 if ! test -s "$srcdir/zeros3.go";then python3 studies/2755/build.py "$parent/zeros3.go" "$srcdir";fi
 sha256sum -c studies/2755/reference.sha256 >/dev/null
 source="$srcdir/zeros3.go"
 blob="$(cat studies/2755/reference.blob)"
 run 2755 ref '^TestBacklogNativeTailPrototype2743$|^TestBacklogNativeTailStore2743$'
 )
fi
if ! test -f studies/2756/out/qualification.exit; then
 (
 srcdir=/workspace/scratch/59970b1bf780/zs-2745-reference
 if ! test -s "$srcdir/zeros3.go";then python3 studies/2745/build.py "$source" "$srcdir";fi
 sha256sum -c studies/2745/reference.sha256 >/dev/null
 source="$srcdir/zeros3.go"
 blob="$(cat studies/2745/reference.blob)"
 run 2756 ref '^TestBacklogReorderedPlanner2756$'
 )
fi
run 2763 native '^TestBacklogPresetKeep2763$'
run 2764 ref '^TestBacklogCompactHashRoute2764$'
if ! test -f studies/2766/out/qualification.exit; then
 (
 srcdir=/workspace/scratch/59970b1bf780/zs-2745-reference
 if ! test -s "$srcdir/zeros3.go";then python3 studies/2745/build.py "$source" "$srcdir";fi
 sha256sum -c studies/2745/reference.sha256 >/dev/null
 source="$srcdir/zeros3.go"
 blob="$(cat studies/2745/reference.blob)"
 run 2766 ref '^TestBacklogReorderedPlanner2766$'
 )
fi
run 2767 native '^TestBacklogPresetKeep2767$'
if ! test -f studies/2768/out/qualification.exit; then
 (
 srcdir=/workspace/scratch/59970b1bf780/zs-2745-reference
 if ! test -s "$srcdir/zeros3.go";then python3 studies/2745/build.py "$source" "$srcdir";fi
 sha256sum -c studies/2745/reference.sha256 >/dev/null
 source="$srcdir/zeros3.go"
 blob="$(cat studies/2745/reference.blob)"
 run 2768 ref '^TestBacklogReorderedPlanner2768$'
 )
fi
run 2774 native '^TestBacklogCheckpointAsked2774$'
if test "$(cat studies/2774/out/qualification.exit 2>/dev/null || true)" = 0 && ! test -f studies/2776/out/qualification.exit; then
 (
 srcdir=/workspace/scratch/59970b1bf780/zs-2774-exact-final
 if ! test -s "$srcdir/zeros3.go";then
  mkdir -p "$srcdir";cp "$source" "$srcdir/zeros3.go"
  patch --fuzz=0 -p1 -d "$srcdir" -i /tmp/zs-resume/studies/2774/out/candidate.patch
 fi
 source="$srcdir/zeros3.go";blob="$(cat studies/2774/out/final-engine.txt)"
 test "$(git hash-object "$source")" = "$blob"
 run 2776 ref '^TestBacklogCheckpointDemandCancellation2776$'
 )
fi
run 2778 native '^TestBacklogConsumerValidated2778$'
run 2781 ref '^TestBacklogConsumerMultiField2781$'
run 2783 native '^TestBacklogConsumer(MultiField|Validated)2783$'

# 2783 terminal qualified; successor #608, do not repeat.
# 2784 test-only, first build failure retained, corrected queue:
if [[ ! -f studies/2784/out/qualification.exit && ! -f studies/2784/out/build.exit ]]; then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2784 '^TestBacklogProspectiveTypedClosure2784$' owner_helpers1467_test.go studies/2784/out >studies/2784/out-launch.txt 2>&1
fi

# 2784 terminal reference PASS; 2785 active test-only.
if [[ ! -f studies/2785/out/qualification.exit && ! -f studies/2785/out/build.exit ]]; then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2785 '^TestBacklogIncrementalTypedClosure2785$' owner_helpers1467_test.go studies/2785/out >studies/2785/out-launch.txt 2>&1
fi

# 2785 terminal reference PASS. 2786 independent actual native numeric conversion.
if [[ ! -f studies/2786/out/qualification.exit && ! -f studies/2786/out/build.exit ]]; then
 bash recovery-support/qualify-independent.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2786 '^TestBacklogExactBudgetDecimal2786$' producer_guard235_test.go owner_helpers1467_test.go studies/2786/out >studies/2786/out-launch.txt 2>&1
fi

# 2787 original MA15 reference, serial after 2786.
if [[ ! -f studies/2787/out/qualification.exit && ! -f studies/2787/out/build.exit ]]; then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2787 '^TestBacklogStatsSharedCapture2787$' owner_helpers1467_test.go studies/2787/out >studies/2787/out-launch.txt 2>&1
fi

# 2786 terminal qualified #609. 2787 terminal reference PASS. 2788 active native.
if [[ ! -f studies/2788/out/qualification.exit && ! -f studies/2788/out/build.exit ]]; then
 bash recovery-support/qualify-independent.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2788 '^TestBacklogStatsSharedNative2788$' producer_guard235_test.go owner_helpers1467_test.go studies/2788/out >studies/2788/out-launch.txt 2>&1
fi

# Independent references, serial behind 2788.
if [[ ! -f studies/2789/out/qualification.exit && ! -f studies/2789/out/build.exit ]]; then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2789 '^TestBacklogTypedOrdinarySharedData2789$' owner_helpers1467_test.go studies/2789/out >studies/2789/out-launch.txt 2>&1
fi
if [[ ! -f studies/2790/out/qualification.exit && ! -f studies/2790/out/build.exit ]]; then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2790 '^TestBacklogGroupedSealSizing2790$' owner_helpers1467_test.go studies/2790/out >studies/2790/out-launch.txt 2>&1
fi

# 2788 terminal accepted #610. 2789 corrected import, old failed-build preserved; 2790 active.

# 2790 terminal reference PASS. 2789 terminal reference failure (oracle distinction), do not rerun.
if [[ ! -f studies/2792/out/qualification.exit && ! -f studies/2792/out/build.exit ]]; then
 bash recovery-support/qualify-independent.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2792 '^TestBacklogGroupedSealNative2792$' producer_guard235_test.go owner_helpers1467_test.go studies/2792/out >studies/2792/out-launch.txt 2>&1
fi
if [[ ! -f studies/2793/out/qualification.exit && ! -f studies/2793/out/build.exit ]]; then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2793 '^TestBacklogTypedOrdinaryClosure2793$' owner_helpers1467_test.go studies/2793/out >studies/2793/out-launch.txt 2>&1
fi

# 2794 separate actual native fold accounting reference.
if [[ ! -f studies/2794/out/qualification.exit && ! -f studies/2794/out/build.exit ]]; then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2794 '^TestBacklogTreeFoldCharge2794$' owner_helpers1467_test.go studies/2794/out >studies/2794/out-launch.txt 2>&1
fi

# 2792 terminal qualified #611. 2795 independent actual repeated debt reference.
if [[ ! -f studies/2795/out/qualification.exit && ! -f studies/2795/out/build.exit ]]; then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2795 '^TestBacklogTreeRepeatedDebt2795$' owner_helpers1467_test.go studies/2795/out >studies/2795/out-launch.txt 2>&1
fi

# 2793 terminal reference PASS. 2794 corrected fixture (old failure stored). 2796 isolated RC reference.
if [[ ! -f studies/2796/out/qualification.exit ]]; then
 bash studies/2796/run.sh >studies/2796/out-launch.txt 2>&1
fi

# 2794/2795 corrected references terminal PASS; 2796 RC reference terminal PASS. 2797 active.
if [[ ! -f studies/2797/out/qualification.exit && ! -f studies/2797/out/build.exit ]]; then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2797 '^TestBacklogTreeShadowDebt2797$' owner_helpers1467_test.go studies/2797/out >studies/2797/out-launch.txt 2>&1
fi

# 2797 terminal reference PASS. 2798 independent native bounded debt recount.
if [[ ! -f studies/2798/out/qualification.exit && ! -f studies/2798/out/build.exit ]]; then
 bash recovery-support/qualify-independent.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2798 '^TestBacklogTreeShadow(Native|HighDebt)2798$' producer_guard235_test.go owner_helpers1467_test.go studies/2798/out >studies/2798/out-launch.txt 2>&1
fi

# 2799 independent retention-price reference.
if [[ ! -f studies/2799/out/qualification.exit && ! -f studies/2799/out/build.exit ]]; then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2799 '^TestBacklogTreeRetentionFold2799$' owner_helpers1467_test.go studies/2799/out >studies/2799/out-launch.txt 2>&1
fi

# 2798 terminal qualified #612. 2800 independent feature framing reference.
if [[ ! -f studies/2800/out/qualification.exit && ! -f studies/2800/out/build.exit ]]; then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2800 '^TestBacklogFeatureFraming2800$' owner_helpers1467_test.go studies/2800/out >studies/2800/out-launch.txt 2>&1
fi

# 2799 and 2800 terminal reference PASS (2800 apparent metric only).
if [[ ! -f studies/2801/out/qualification.exit && ! -f studies/2801/out/build.exit ]]; then
 bash recovery-support/qualify-independent.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2801 '^TestBacklogTreeKeep(Fold|SameData)2801$' producer_guard235_test.go owner_helpers1467_test.go studies/2801/out >studies/2801/out-launch.txt 2>&1
fi
if [[ ! -f studies/2802/out/qualification.exit && ! -f studies/2802/out/build.exit ]]; then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2802 '^TestBacklogFeatureFramingPhysical2802$' owner_helpers1467_test.go studies/2802/out >studies/2802/out-launch.txt 2>&1
fi

# 2801 qualified #613. 2802 terminal physical reference PASS. 2803 native current F framing.
if [[ ! -f studies/2803/out/qualification.exit && ! -f studies/2803/out/build.exit ]]; then
 bash recovery-support/qualify-independent.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2803 '^TestBacklogFeatureFramingNative2803$' producer_guard235_test.go owner_helpers1467_test.go studies/2803/out >studies/2803/out-launch.txt 2>&1
fi

# 2804 actual old/new binary compatibility reference ready only after exact final 2803 replay source reconstructed and expected-engine.sha256 exists.
if [[ -f /tmp/zs-base2803final/zeros3.go && -f studies/2804/expected-engine.sha256 && ! -f studies/2804/out/qualification.exit && ! -f studies/2804/out/build.exit ]]; then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2804 '^TestBacklogFeatureBinaryTransition2804$' owner_helpers1467_test.go studies/2804/out >studies/2804/out-launch.txt 2>&1
fi

# 2803 terminal native gates PASS, acceptance held pending standalone actual transition.
# Reconstruct exact single candidate source if the private temp was reset.
if [[ ! -f /tmp/zs-base2803final/zeros3.go && -f studies/2803/out/candidate.patch ]]; then
 mkdir -p /tmp/zs-base2803final
 cp /tmp/zs-base235/zeros3.go /tmp/zs-base2803final/zeros3.go
 (cd /tmp/zs-base2803final && patch --fuzz=0 -p1 < /tmp/zs-resume/studies/2803/out/candidate.patch)
 test "$(git hash-object /tmp/zs-base2803final/zeros3.go)" = "e36d814eb99a91a862eb72d59453982056900828"
 test "$(sha256sum /tmp/zs-base2803final/zeros3.go |cut -d' ' -f1)" = "84cf538b3bac74bb7cdbcdfbfe30f70c68bbc9029636cdc6a37f108cc4c14635"
fi
if [[ ! -f studies/2804/out/qualification.exit && ! -f studies/2804/out/build.exit ]]; then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2804 '^TestBacklogFeatureBinaryTransition2804$' owner_helpers1467_test.go studies/2804/out >studies/2804/out-launch.txt 2>&1
fi
# 2805 external VDS terminal reference PASS. 2806 aligned external catalog reference.
if [[ ! -f studies/2806/out/qualification.exit ]]; then
 bash studies/2806/run.sh >studies/2806/out-launch.txt 2>&1
fi

# 2803/2804 terminal qualified #614. 2806 terminal external reference PASS.
if [[ ! -f studies/2807/out/qualification.exit && ! -f studies/2807/out/build.exit ]]; then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2807 '^TestBacklogAlignedVDSCatalogNative2807$' owner_helpers1467_test.go studies/2807/out >studies/2807/out-launch.txt 2>&1
fi

# 2807/2808 terminal reference PASS. 2809 actual native reference.
if [[ ! -f studies/2809/out/qualification.exit && ! -f studies/2809/out/build.exit ]]; then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2809 '^TestBacklogAlignedVDSReadThrough2809$' owner_helpers1467_test.go studies/2809/out >studies/2809/out-launch.txt 2>&1
fi

# 2809 terminal native reference PASS. 2810 terminal external reference PASS.
if [[ ! -f studies/2811/out/qualification.exit && ! -f studies/2811/out/build.exit ]]; then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2811 '^TestBacklogDurableVirtualTree2811$' owner_helpers1467_test.go studies/2811/out >studies/2811/out-launch.txt 2>&1
fi

# 2811 corrected actual native reference PASS. 2812 candidate remains independent.
if [[ ! -f studies/2812/out/qualification.exit && ! -f studies/2812/out/build.exit ]]; then
 bash recovery-support/qualify-independent.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2812 '^TestBacklog(NativeDatasetView|DatasetViewBoundaries)2812$' producer_guard235_test.go owner_helpers1467_test.go studies/2812/out >studies/2812/out-launch.txt 2>&1
fi

# 2812 terminal native qualified. 2813/2815 terminal external reference PASS.
if [[ ! -f studies/2814/out/qualification.exit && ! -f studies/2814/out/build.exit ]]; then
 bash recovery-support/qualify-independent.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2814 '^TestBacklog(NativeDatasetView2812|DatasetViewBoundaries2812|DatasetViewCLI2814)$' producer_guard235_test.go owner_helpers1467_test.go studies/2814/out >studies/2814/out-launch.txt 2>&1
fi
if [[ ! -f studies/2816/out/qualification.exit && ! -f studies/2816/out/build.exit ]]; then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2816 '^TestBacklogViewCatalogPhysical2816$' owner_helpers1467_test.go studies/2816/out >studies/2816/out-launch.txt 2>&1
fi

# 2814 terminal qualified successor #615, not additive.
if [[ ! -f studies/2817/out/qualification.exit && ! -f studies/2817/out/build.exit ]]; then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2817 '^TestBacklogProtectedInventoryProjection2817$' owner_helpers1467_test.go studies/2817/out >studies/2817/out-launch.txt 2>&1
fi

# 2816 terminal stock actual reference PASS. 2818 same-slot successor, not additive.
if [[ ! -f studies/2818/out/qualification.exit && ! -f studies/2818/out/build.exit ]]; then
 bash recovery-support/qualify-independent.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2818 '^TestBacklog(NativeDatasetView2812|DatasetViewBoundaries2812|DatasetViewCLI2814|DatasetViewCatalogEncoding2818)$' producer_guard235_test.go owner_helpers1467_test.go studies/2818/out >studies/2818/out-launch.txt 2>&1
fi

# 2817 initial fixture failure moved aside; corrected reference above runs if needed.
if [[ ! -f studies/2819/out/qualification.exit && ! -f studies/2819/out/build.exit ]]; then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2819 '^TestBacklogProtectedOwnerInventory2819$' owner_helpers1467_test.go studies/2819/out >studies/2819/out-launch.txt 2>&1
fi

if [[ ! -f studies/2820/out/qualification.exit && ! -f studies/2820/out/build.exit ]]; then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2820 '^TestBacklogSparseVirtualSource2820$' owner_helpers1467_test.go studies/2820/out >studies/2820/out-launch.txt 2>&1
fi

# 2817 corrected terminal PASS. 2821 exact protected generation identity capability.
if [[ ! -f studies/2821/out/qualification.exit && ! -f studies/2821/out/build.exit ]]; then
 bash recovery-support/qualify-independent.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2821 '^TestBacklogExactProtectedRestore2821$' producer_guard235_test.go owner_helpers1467_test.go studies/2821/out >studies/2821/out-launch.txt 2>&1
fi
if [[ ! -f studies/2822/out/qualification.exit && ! -f studies/2822/out/build.exit ]]; then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2822 '^TestBacklogProtectedTierInventory2822$' owner_helpers1467_test.go studies/2822/out >studies/2822/out-launch.txt 2>&1
fi

# 2821 terminal native qualified #616, 2823 same-slot successor to #615.
if [[ ! -f studies/2823/out/qualification.exit && ! -f studies/2823/out/build.exit ]]; then
 bash recovery-support/qualify-independent.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2823 '^TestBacklog(NativeDatasetView2812|DatasetViewBoundaries2812|DatasetViewCLI2814|DatasetViewCatalogEncoding2818|SparseDatasetView2823|HugeProjectedDatasetView2823)$' producer_guard235_test.go owner_helpers1467_test.go studies/2823/out >studies/2823/out-launch.txt 2>&1
fi

# 2822 terminal reference PASS. 2824 same-slot successor #616.
if [[ ! -f studies/2824/out/qualification.exit && ! -f studies/2824/out/build.exit ]]; then
 bash recovery-support/qualify-independent.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2824 '^TestBacklog(ExactProtectedRestore2821|ProtectedDomainPlan2824)$' producer_guard235_test.go owner_helpers1467_test.go studies/2824/out >studies/2824/out-launch.txt 2>&1
fi

# 2823 terminal qualified successor #615, exact dependency source required.
if [[ ! -f studies/2825/out/qualification.exit && ! -f studies/2825/out/build.exit ]]; then
 mkdir -p /tmp/zs-base2823
 if [[ ! -f /tmp/zs-base2823/zeros3.go ]];then
  cp /tmp/zs-base235/zeros3.go /tmp/zs-base2823/
  (cd /tmp/zs-base2823;patch --fuzz=0 -p1 < /tmp/zs-resume/studies/2823/out/candidate.patch)
 fi
 [[ "$(git hash-object /tmp/zs-base2823/zeros3.go)" == 73a9f3164018a00a60d25554d1a48195a6c489c7 ]]
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base2823/zeros3.go 73a9f3164018a00a60d25554d1a48195a6c489c7 studies/2825 '^TestBacklogDatasetBatchInterchange2825$' owner_helpers1467_test.go studies/2825/out >studies/2825/out-launch.txt 2>&1
fi
if [[ -f studies/2825/out/qualification.exit && "$(cat studies/2825/out/qualification.exit)" == 0 && ! -f studies/2825/out/external.exit ]];then
 bash studies/2825/run-external.sh >studies/2825/out-external.txt 2>&1
fi

# 2824 terminal successor #616, 2825 terminal native/external, 2826 terminal single-source reference.
if [[ ! -f studies/2826/out/qualification.exit && ! -f studies/2826/out/build.exit ]]; then
 mkdir -p /tmp/zs-base2824
 if [[ ! -f /tmp/zs-base2824/zeros3.go ]];then
  cp /tmp/zs-base235/zeros3.go /tmp/zs-base2824/
  (cd /tmp/zs-base2824;patch --fuzz=0 -p1 < /tmp/zs-resume/studies/2824/out/candidate.patch)
 fi
 [[ "$(git hash-object /tmp/zs-base2824/zeros3.go)" == 75148055992b9c2217e5a850e468678de7fc1dc6 ]]
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base2824/zeros3.go 75148055992b9c2217e5a850e468678de7fc1dc6 studies/2826 '^TestBacklogProtectedPackedOwner2826$' owner_helpers1467_test.go studies/2826/out >studies/2826/out-launch.txt 2>&1
fi
if [[ ! -f studies/2827/out/qualification.exit && ! -f studies/2827/out/build.exit ]]; then
 bash recovery-support/qualify-independent.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2827 '^TestBacklog(DatasetViewCLI2814|NativeDatasetBatch2827|DatasetBatchCLI2827)$' producer_guard235_test.go owner_helpers1467_test.go studies/2827/out >studies/2827/out-launch.txt 2>&1
fi
if [[ -f studies/2827/out/qualification.exit && "$(cat studies/2827/out/qualification.exit)" == 0 && ! -f studies/2827/out/external.exit ]];then
 bash studies/2827/run-external.sh >studies/2827/out-external.txt 2>&1
fi

# 2827 terminal native + independent external qualified successor #615.
if [[ ! -f studies/2828/out/qualification.exit && ! -f studies/2828/out/build.exit ]]; then
 bash recovery-support/qualify-independent.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2828 '^TestBacklog(ExactProtectedRestore2821|ProtectedDomainPlan2824|PackedOwnerPlan2828)$' producer_guard235_test.go owner_helpers1467_test.go studies/2828/out >studies/2828/out-launch.txt 2>&1
fi
if [[ ! -f studies/2829/out/qualification.exit && ! -f studies/2829/out/build.exit ]]; then
 [[ "$(git hash-object /tmp/zs-base2823/zeros3.go)" == 73a9f3164018a00a60d25554d1a48195a6c489c7 ]]
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base2823/zeros3.go 73a9f3164018a00a60d25554d1a48195a6c489c7 studies/2829 '^TestBacklogCaptureDatasetView2829$' owner_helpers1467_test.go studies/2829/out >studies/2829/out-launch.txt 2>&1
fi

# 2828 terminal qualified successor #616, 2829 terminal single-source PASS.
if [[ ! -f studies/2831/out/qualification.exit && ! -f studies/2831/out/build.exit ]]; then
 mkdir -p /tmp/zs-base2828
 if [[ ! -f /tmp/zs-base2828/zeros3.go ]];then
  cp /tmp/zs-base235/zeros3.go /tmp/zs-base2828/
  (cd /tmp/zs-base2828;patch --fuzz=0 -p1 < /tmp/zs-resume/studies/2828/out/candidate.patch)
 fi
 [[ "$(git hash-object /tmp/zs-base2828/zeros3.go)" == 66352cc69fa6120461861b7528b77c5096c522e5 ]]
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base2828/zeros3.go 66352cc69fa6120461861b7528b77c5096c522e5 studies/2831 '^TestBacklogPackedOwnerWave2831$' owner_helpers1467_test.go studies/2831/out >studies/2831/out-launch.txt 2>&1
fi
if [[ ! -f studies/2832/out/oracle.exit ]];then
 bash studies/2832/run-oracle.sh >studies/2832/out-oracle.txt 2>&1
fi
if [[ ! -f studies/2832/out/qualification.exit && ! -f studies/2832/out/build.exit ]];then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2832 '^TestBacklogExactSparseArrayFacts2832$' owner_helpers1467_test.go studies/2832/out >studies/2832/out-launch.txt 2>&1
fi

# 2831/2832 terminal references PASS. 2833 and 2834 same-slot successors.
if [[ ! -f studies/2833/out/qualification.exit && ! -f studies/2833/out/build.exit ]]; then
 bash recovery-support/qualify-independent.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2833 '^TestBacklog(CaptureDatasetBinding2833|CaptureDatasetCLI2833|DatasetViewCLI2814|DatasetBatchCLI2827)$' producer_guard235_test.go owner_helpers1467_test.go studies/2833/out >studies/2833/out-launch.txt 2>&1
fi
if [[ ! -f studies/2834/out/qualification.exit && ! -f studies/2834/out/build.exit ]]; then
 bash recovery-support/qualify-independent.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2834 '^TestBacklog(ExactProtectedRestore2821|ProtectedDomainPlan2824|PackedOwnerPlan2828)$' producer_guard235_test.go owner_helpers1467_test.go studies/2834/out >studies/2834/out-launch.txt 2>&1
fi

# 2833/2834 terminal same-slot successors. 2835 external producer terminal PASS.
if [[ ! -f studies/2835/out/qualification.exit ]]; then
 bash studies/2835/run.sh >studies/2835/out-launch.txt 2>&1
fi
if [[ ! -f studies/2836/out/qualification.exit && ! -f studies/2836/out/build.exit ]]; then
 bash recovery-support/qualify-independent.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2836 '^TestBacklogNativeArrayFacts2836$' producer_guard235_test.go owner_helpers1467_test.go studies/2836/out >studies/2836/out-launch.txt 2>&1
fi

# 2836 terminal native qualified #617. 2837 corrected test-only reference.
if [[ ! -f studies/2837/out/qualification.exit && ! -f studies/2837/out/build.exit ]]; then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2837 '^TestBacklogNativeArrayRecipeFacts2837$' owner_helpers1467_test.go studies/2837/out >studies/2837/out-launch.txt 2>&1
fi
if [[ ! -f studies/2838/out/qualification.exit ]];then
 bash studies/2838/run.sh >studies/2838/out-launch.txt 2>&1
fi

# 2837 second fixture expectation corrected and original failure stored separately.
if [[ ! -f studies/2839/out/qualification.exit && ! -f studies/2839/out/build.exit ]]; then
 bash recovery-support/qualify-independent.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2839 '^TestBacklog(NativeArrayFacts2836|ComplexArrayFacts2839)$' producer_guard235_test.go owner_helpers1467_test.go studies/2839/out >studies/2839/out-launch.txt 2>&1
fi

# 2837 corrected reference terminal PASS. 2839 terminal qualified successor #617.
if [[ ! -f studies/2840/out/qualification.exit && ! -f studies/2840/out/build.exit ]]; then
 mkdir -p /tmp/zs-base2836
 if [[ ! -f /tmp/zs-base2836/zeros3.go ]];then
  cp /tmp/zs-base235/zeros3.go /tmp/zs-base2836/
  (cd /tmp/zs-base2836;patch --fuzz=0 -p1 < /tmp/zs-resume/studies/2836/out/candidate.patch)
 fi
 [[ "$(git hash-object /tmp/zs-base2836/zeros3.go)" == a523b2aec52b6b65a0b0daa135f109825692d455 ]]
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base2836/zeros3.go a523b2aec52b6b65a0b0daa135f109825692d455 studies/2840 '^TestBacklogVerifiedWarmArrayFacts2840$' owner_helpers1467_test.go studies/2840/out >studies/2840/out-launch.txt 2>&1
fi

# 2840 terminal reference PASS. 2841 external actual weather producer and 2842/2843 references terminal PASS.
if [[ ! -f studies/2841/out/qualification.exit ]];then
 mkdir -p /workspace/scratch/59970b1bf780/zs-weather2841-fixtures
 bash studies/2841/run.sh >studies/2841/out-launch.txt 2>&1
fi
if [[ ! -f studies/2842/out/qualification.exit && ! -f studies/2842/out/build.exit ]];then
 mkdir -p /tmp/zs-base2839
 if [[ ! -f /tmp/zs-base2839/zeros3.go ]];then
  cp /tmp/zs-base235/zeros3.go /tmp/zs-base2839/
  (cd /tmp/zs-base2839;patch --fuzz=0 -p1 < /tmp/zs-resume/studies/2839/out/candidate.patch)
 fi
 [[ "$(git hash-object /tmp/zs-base2839/zeros3.go)" == 55aacb53fc03d038c476cb4d7e58bdd916312ece ]]
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base2839/zeros3.go 55aacb53fc03d038c476cb4d7e58bdd916312ece studies/2842 '^TestBacklogNativeNarrowArrayFacts2842$' owner_helpers1467_test.go studies/2842/out >studies/2842/out-launch.txt 2>&1
fi
if [[ ! -f studies/2843/out/qualification.exit && ! -f studies/2843/out/build.exit ]];then
 [[ "$(git hash-object /tmp/zs-base2839/zeros3.go)" == 55aacb53fc03d038c476cb4d7e58bdd916312ece ]]
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base2839/zeros3.go 55aacb53fc03d038c476cb4d7e58bdd916312ece studies/2843 '^TestBacklogArrayUnitFactsTraversal2843$' owner_helpers1467_test.go studies/2843/out >studies/2843/out-launch.txt 2>&1
fi
if [[ ! -f studies/2844/out/qualification.exit && ! -f studies/2844/out/build.exit ]];then
 bash recovery-support/qualify-independent.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2844 '^TestBacklog(NativeArrayFacts2836|ComplexArrayFacts2839|ArrayDirectCellGeometry2844|NativeDirectArrayFacts2844)$' producer_guard235_test.go owner_helpers1467_test.go studies/2844/out >studies/2844/out-launch.txt 2>&1
fi
if [[ ! -f studies/2845/out/qualification.exit && ! -f studies/2845/out/build.exit ]];then
 bash recovery-support/qualify-independent.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2845 '^TestBacklog(NativeArrayFacts2836|ArrayFactsCLIHelper2836|ComplexArrayFacts2839|ArrayDirectCellGeometry2844|NativeDirectArrayFacts2844|NativeArrayFactsMemo2845)$' producer_guard235_test.go owner_helpers1467_test.go studies/2845/out >studies/2845/out-launch.txt 2>&1
fi
if [[ ! -f studies/2846/out/qualification.exit && ! -f studies/2846/out/build.exit ]];then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2846 '^TestBacklogLogicalRepackBudget2846$' owner_helpers1467_test.go studies/2846/out >studies/2846/out-launch.txt 2>&1
fi
if [[ ! -f studies/2847/out/qualification.exit && ! -f studies/2847/out/build.exit ]];then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2847 '^TestBacklogNativeDeadFrameGeometry2847$' owner_helpers1467_test.go studies/2847/out >studies/2847/out-launch.txt 2>&1
fi
if [[ ! -f studies/2848/out/qualification.exit && ! -f studies/2848/out/build.exit ]];then
 bash recovery-support/run-2848-after-2845.sh
fi
if [[ ! -f studies/2850/out/qualification.exit && ! -f studies/2850/out/build.exit ]];then
 bash recovery-support/qualify-independent.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2850 '^TestBacklog(NativeLogicalCarryBudget2850|CarryBudgetCLI2850)$' producer_guard235_test.go owner_helpers1467_test.go studies/2850/out >studies/2850/out-launch.txt 2>&1
fi
if [[ ! -f studies/2851/out/qualification.exit && ! -f studies/2851/out/build.exit ]];then
 bash recovery-support/qualify-independent.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2851 '^TestBacklog(NativeArrayFacts2836|ArrayFactsCLIHelper2836|ComplexArrayFacts2839|ArrayDirectCellGeometry2844|NativeDirectArrayFacts2844|NativeArrayFactsMemo2845)$' producer_guard235_test.go owner_helpers1467_test.go studies/2851/out >studies/2851/out-launch.txt 2>&1
fi
if [[ ! -f studies/2852/out/qualification.exit && ! -f studies/2852/out/build.exit ]];then
 bash recovery-support/run-2852-after-2851.sh
fi
if [[ ! -f studies/2853/out/qualification.exit && ! -f studies/2853/out/build.exit ]];then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2853 '^TestBacklogPublishedRootCharge2853$' owner_helpers1467_test.go studies/2853/out >studies/2853/out-launch.txt 2>&1
fi
if [[ ! -f studies/2854/out/qualification.exit && ! -f studies/2854/out/build.exit ]];then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2854 '^TestBacklogNativeBundleRuns2854$' owner_helpers1467_test.go studies/2854/out >studies/2854/out-launch.txt 2>&1
fi
if [[ ! -f studies/2855/out/qualification.exit && ! -f studies/2855/out/build.exit ]];then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2855 '^TestBacklogNativeManifestPlan2855$' owner_helpers1467_test.go studies/2855/out >studies/2855/out-launch.txt 2>&1
fi
if [[ ! -f studies/2856/out/qualification.exit && ! -f studies/2856/out/build.exit ]];then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2856 '^TestBacklogNativeGroupedCursorReuse2856$' owner_helpers1467_test.go studies/2856/out >studies/2856/out-launch.txt 2>&1
fi
if [[ ! -f studies/2857/out/qualification.exit && ! -f studies/2857/out/build.exit ]];then
 bash recovery-support/run-2857-after-2851.sh
fi
if [[ ! -f studies/2858/out/qualification.exit && ! -f studies/2858/out/build.exit ]];then
 bash recovery-support/qualify-independent.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2858 '^TestBacklogNativeBundlePlanLifetime2858$' producer_guard235_test.go owner_helpers1467_test.go studies/2858/out >studies/2858/out-launch.txt 2>&1
fi
if [[ ! -f studies/2859/out/qualification.exit && ! -f studies/2859/out/build.exit ]];then
 bash recovery-support/qualify-independent.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2859 '^TestBacklogNativeManifestPlanFusion2859$' producer_guard235_test.go owner_helpers1467_test.go studies/2859/out >studies/2859/out-launch.txt 2>&1
fi
if [[ ! -f studies/2860/out/qualification.exit && ! -f studies/2860/out/build.exit ]];then
 bash recovery-support/qualify-independent.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2860 '^TestBacklogNativeGroupedCursorBoundary2860$' producer_guard235_test.go owner_helpers1467_test.go studies/2860/out >studies/2860/out-launch.txt 2>&1
fi
if [[ ! -f studies/2861/out/qualification.exit && ! -f studies/2861/out/build.exit ]];then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2861 '^TestBacklogMixedPublishedRootCharge2861$' owner_helpers1467_test.go studies/2861/out >studies/2861/out-launch.txt 2>&1
fi
if [[ ! -f studies/2862/out/qualification.exit && ! -f studies/2862/out/build.exit ]];then
 bash recovery-support/qualify-independent.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2862 '^TestBacklog(NativeArrayFacts2836|ArrayFactsCLIHelper2836|ComplexArrayFacts2839|ArrayDirectCellGeometry2844|NativeDirectArrayFacts2844|NativeArrayFactsMemo2845)$' producer_guard235_test.go owner_helpers1467_test.go studies/2862/out >studies/2862/out-launch.txt 2>&1
fi
if [[ ! -f studies/2863/out/qualification.exit && ! -f studies/2863/out/build.exit ]];then
 bash recovery-support/run-2863-after-2862.sh
fi
if [[ ! -f studies/2864/out/qualification.exit && ! -f studies/2864/out/build.exit ]];then
 bash recovery-support/qualify-independent.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2864 '^TestBacklogNativeRepInterest2864$' producer_guard235_test.go owner_helpers1467_test.go studies/2864/out >studies/2864/out-launch.txt 2>&1
fi
if [[ ! -f studies/2865/out/qualification.exit && ! -f studies/2865/out/build.exit ]];then
 bash recovery-support/qualify-independent.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2865 '^TestBacklogNativeRootShapeCharge2865$' producer_guard235_test.go owner_helpers1467_test.go studies/2865/out >studies/2865/out-launch.txt 2>&1
fi
if [[ ! -f studies/2866/out/qualification.exit && ! -f studies/2866/out/build.exit ]];then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2866 '^TestBacklogNativeRootDescSlabs2866$' owner_helpers1467_test.go studies/2866/out >studies/2866/out-launch.txt 2>&1
fi
if [[ ! -f studies/2867/out/qualification.exit && ! -f studies/2867/out/build.exit ]];then
 bash recovery-support/run-2867-after-2859.sh
fi
if [[ ! -f studies/2868/out/qualification.exit && ! -f studies/2868/out/build.exit ]];then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2868 '^TestBacklogNativeProjectedManifest2868$' owner_helpers1467_test.go studies/2868/out >studies/2868/out-launch.txt 2>&1
fi
if [[ ! -f studies/2869/out/qualification.exit && ! -f studies/2869/out/build.exit ]];then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2869 '^TestBacklogNativePagedManifestProjection2869$' owner_helpers1467_test.go studies/2869/out >studies/2869/out-launch.txt 2>&1
fi
if [[ ! -f studies/2870/out/qualification.exit && ! -f studies/2870/out/build.exit ]];then
 bash recovery-support/qualify-independent.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2870 '^TestBacklogNativeStatsBucketCapture2870$' producer_guard235_test.go owner_helpers1467_test.go studies/2870/out >studies/2870/out-launch.txt 2>&1
fi
if [[ ! -f studies/2871/out/qualification.exit && ! -f studies/2871/out/build.exit ]];then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2871 '^TestBacklogNativeRangeStagingPressure2871$' owner_helpers1467_test.go studies/2871/out >studies/2871/out-launch.txt 2>&1
fi
if [[ ! -f studies/2872/out/qualification.exit && ! -f studies/2872/out/build.exit ]];then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2872 '^TestBacklogOrdinaryGzipMemberConcat2872$' owner_helpers1467_test.go studies/2872/out >studies/2872/out-launch.txt 2>&1
fi
if [[ ! -f studies/2873/out/qualification.exit && ! -f studies/2873/out/build.exit ]];then
 bash recovery-support/qualify-independent.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2873 '^TestBacklogNative(ManifestProjection2873|PagedProjection2873)$' producer_guard235_test.go owner_helpers1467_test.go studies/2873/out >studies/2873/out-launch.txt 2>&1
fi
if [[ ! -f studies/2874/out/qualification.exit && ! -f studies/2874/out/build.exit ]];then
 bash recovery-support/qualify-independent.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2874 '^TestBacklogNativeShortDescriptorOffsets2874$' producer_guard235_test.go owner_helpers1467_test.go studies/2874/out >studies/2874/out-launch.txt 2>&1
fi
if [[ ! -f studies/2876/out/qualification.exit && ! -f studies/2876/out/build.exit ]];then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2876 '^TestBacklogActualEStargzGzipConcat2876$' owner_helpers1467_test.go studies/2876/out >studies/2876/out-launch.txt 2>&1
fi
if [[ ! -f studies/2877/out/qualification.exit && ! -f studies/2877/out/build.exit ]];then
 bash recovery-support/qualify-independent.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2877 '^TestBacklogNativeRangeStagingBound2877$' producer_guard235_test.go owner_helpers1467_test.go studies/2877/out >studies/2877/out-launch.txt 2>&1
fi
if [[ ! -f studies/2878/out/qualification.exit && ! -f studies/2878/out/build.exit ]];then
 bash recovery-support/run-2878-after-2865.sh
fi
if [[ ! -f studies/2880/out/qualification.exit && ! -f studies/2880/out/build.exit ]];then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2880 '^TestBacklogActualBGZFGzipConcat2880$' owner_helpers1467_test.go studies/2880/out >studies/2880/out-launch.txt 2>&1
fi
if [[ ! -f studies/2883/out/qualification.exit && ! -f studies/2883/out/build.exit ]];then
 bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2883 '^TestBacklogNativeSelectiveEStargzProof2883$' owner_helpers1467_test.go studies/2883/out >studies/2883/out-launch.txt 2>&1
fi
if [[ ! -f studies/2881/out/qualification.exit && ! -f studies/2881/out/build.exit ]];then
 bash recovery-support/qualify-independent.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 studies/2881 '^TestBacklogNativeOrdinaryGzipConcat2881$' producer_guard235_test.go owner_helpers1467_test.go studies/2881/out >studies/2881/out-launch.txt 2>&1
fi
# The current queue's trailing stages are independent of previous full gates.
# After interruption, run only if the original lease is no longer held.
resumeLast() {
 local n="$1" kind="$2" re="$3" dir="studies/$1"
 test -f "$dir/out/qualification.exit" && return 0
 for phase in build panel producer-update race-build race; do
  if test -f "$dir/out/$phase.exit" && test "$(cat "$dir/out/$phase.exit")" != 0; then
   echo "Preserving terminal failed phase $n/$phase"; return 0
  fi
 done
 if test -d "$dir/out"; then mv "$dir/out" "$dir/out-interrupted-$(date -u +%Y%m%dT%H%M%S)"; fi
 if test "$kind" = native; then
  bash recovery-support/qualify-independent.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "$dir" "$re" producer_guard235_test.go owner_helpers1467_test.go "$dir/out" || true
 else
  bash recovery-support/qualify-reference.single-20261226T1617.sh /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "$dir" "$re" owner_helpers1467_test.go "$dir/out" || true
 fi
}
export -f resumeLast
bash -c 'resumeLast 2881 native "^TestBacklogNativeOrdinaryGzipConcat2881$"'
if ! test -s /workspace/scratch/59970b1bf780/zs-gzi2885/bgziptest.txt.gz.gzi; then
 python studies/2885/fetch.py /workspace/scratch/59970b1bf780/zs-gzi2885
fi
bash -c 'resumeLast 2886 ref "^TestBacklogActualNativeBGZFIndex2886$"'
if test -f studies/2881/out/qualification.exit && test "$(cat studies/2881/out/qualification.exit)" = 0 && ! test -f studies/2887/out/qualification.exit; then
 terminal=0
 for phase in build panel producer-update race-build race; do
  if test -f "studies/2887/out/$phase.exit" && test "$(cat "studies/2887/out/$phase.exit")" != 0; then terminal=1; fi
 done
 if test "$terminal" = 0; then
  if test -d studies/2887/out; then mv studies/2887/out "studies/2887/out-interrupted-$(date -u +%Y%m%dT%H%M%S)"; fi
  bash recovery-support/run-2887-after-2881.sh || true
 fi
fi
if test -f studies/2881/out/qualification.exit && test "$(cat studies/2881/out/qualification.exit)" = 0 && ! test -f studies/2888/out/qualification.exit; then
 terminal=0
 for phase in build panel producer-update race-build race; do
  if test -f "studies/2888/out/$phase.exit" && test "$(cat "studies/2888/out/$phase.exit")" != 0; then terminal=1; fi
 done
 if test "$terminal" = 0; then
  if test -d studies/2888/out; then mv studies/2888/out "studies/2888/out-interrupted-$(date -u +%Y%m%dT%H%M%S)"; fi
  bash recovery-support/run-2888-after-2881.sh || true
 fi
fi
resumeLast 2890 native '^TestBacklogNativeFileTreeBGZF2890$'
if ! test -s /workspace/scratch/59970b1bf780/zs-bai2891/range.bam.bai; then
 python studies/2891/fetch.py /workspace/scratch/59970b1bf780/zs-bai2891
fi
if ! test -s studies/2891/out/virtual-positions.tsv; then
 mkdir -p studies/2891/out
 python studies/2891/virtual-index.py /workspace/scratch/59970b1bf780/zs-bai2891 studies/2891/out/virtual-positions.tsv >/dev/null
fi
resumeLast 2892 native '^TestBacklogNative(FileTreeBGZF2890|BGZFVirtual2892)$'
if test -f studies/2892/out/qualification.exit && test "$(cat studies/2892/out/qualification.exit)" = 0 && ! test -f studies/2893/out/qualification.exit; then
 terminal=0
 for phase in build panel producer-update race-build race; do
  if test -f "studies/2893/out/$phase.exit" && test "$(cat "studies/2893/out/$phase.exit")" != 0; then terminal=1; fi
 done
 if test "$terminal" = 0; then
  if test -d studies/2893/out; then mv studies/2893/out "studies/2893/out-interrupted-$(date -u +%Y%m%dT%H%M%S)"; fi
  bash recovery-support/run-2893-after-2892.sh || true
 fi
fi
resumeLast 2895 native '^TestBacklogNative(FileTreeBGZF2890|BGZFVirtual2892|BGZFVerifiedMemo2895)$'
if ! test -s /workspace/scratch/59970b1bf780/zs-cram2894/range.cram; then
 python studies/2894/fetch.py /workspace/scratch/59970b1bf780/zs-cram2894
fi
if ! test -s studies/2894/out/gzip-spans.tsv; then
 mkdir -p studies/2894/out
 python studies/2894/geometry-spans.py /workspace/scratch/59970b1bf780/zs-cram2894 studies/2894/out/gzip-spans.tsv >/dev/null
fi
resumeLast 2896 ref '^TestBacklogNativeCRAMExactGzipChild2896$'
resumeLast 2899 ref '^TestBacklogCRAMRANSExactTable2899$'
if ! test -s /workspace/scratch/59970b1bf780/zs-rans2900/manifest.json; then
 if ! test -s /workspace/scratch/59970b1bf780/zs-htscodecs2897/libhtscodecs-reference.so; then
  python studies/2897/fetch.py /workspace/scratch/59970b1bf780/zs-htscodecs2897
  bash recovery-support/../studies/2897/build-reference.sh /workspace/scratch/59970b1bf780/zs-htscodecs2897
 fi
 python studies/2900/make-family.py /workspace/scratch/59970b1bf780/zs-cram2894 /workspace/scratch/59970b1bf780/zs-htscodecs2897 studies/2897/out/result.json /workspace/scratch/59970b1bf780/zs-rans2900 >/dev/null
fi
resumeLast 2901 ref '^TestBacklogRANSExactTableFamily2901$'
if test -f studies/2902/out/panel.exit && test "$(cat studies/2902/out/panel.exit)" = 1 && grep -q 'opaque codec should not be claimed supported quickcheck30-truncated.cram' studies/2902/out/panel.txt; then
 resumeLast 2903 native '^TestBacklogNativeCRAMBlockView2902$'
else
 resumeLast 2902 native '^TestBacklogNativeCRAMBlockView2902$'
fi
if test -f studies/2903/out/qualification.exit && test "$(cat studies/2903/out/qualification.exit)" = 0 && ! test -f studies/2904/out/qualification.exit; then
 terminal=0
 for phase in build panel producer-update race-build race; do
  if test -f "studies/2904/out/$phase.exit" && test "$(cat "studies/2904/out/$phase.exit")" != 0; then terminal=1; fi
 done
 if test "$terminal" = 0; then
  if test -d studies/2904/out; then mv studies/2904/out "studies/2904/out-interrupted-$(date -u +%Y%m%dT%H%M%S)"; fi
  bash recovery-support/run-2904-after-2903.sh || true
 fi
fi
if test -f studies/2904/out/qualification.exit && test "$(cat studies/2904/out/qualification.exit)" = 0 && ! test -f studies/2906/out/qualification.exit; then
 if ! test -s /workspace/scratch/59970b1bf780/zs-cram2905/manifest.json; then
  if ! test -s /workspace/scratch/59970b1bf780/zs-htscodecs2897/libhtscodecs-reference.so; then
   python studies/2897/fetch.py /workspace/scratch/59970b1bf780/zs-htscodecs2897
   bash studies/2897/build-reference.sh /workspace/scratch/59970b1bf780/zs-htscodecs2897
  fi
  python studies/2905/cram-family.py /workspace/scratch/59970b1bf780/zs-cram2894 /workspace/scratch/59970b1bf780/zs-htscodecs2897 /workspace/scratch/59970b1bf780/zs-cram2905 >/dev/null
 fi
 terminal=0
 for phase in build panel producer-update race-build race; do
  if test -f "studies/2906/out/$phase.exit" && test "$(cat "studies/2906/out/$phase.exit")" != 0; then terminal=1; fi
 done
 if test "$terminal" = 0; then
  if test -d studies/2906/out; then mv studies/2906/out "studies/2906/out-interrupted-$(date -u +%Y%m%dT%H%M%S)"; fi
  bash recovery-support/run-2906-after-2904.sh || true
 fi
fi
if test -f studies/2904/out/qualification.exit && test "$(cat studies/2904/out/qualification.exit)" = 0 && ! test -f studies/2907/out/qualification.exit; then
 terminal=0
 for phase in build panel producer-update race-build race; do
  if test -f "studies/2907/out/$phase.exit" && test "$(cat "studies/2907/out/$phase.exit")" != 0; then terminal=1; fi
 done
 if test "$terminal" = 0; then
  if test -d studies/2907/out; then mv studies/2907/out "studies/2907/out-interrupted-$(date -u +%Y%m%dT%H%M%S)"; fi
  bash recovery-support/run-2907-after-2904.sh || true
 fi
fi
if test -f studies/2913/out/build.exit && test "$(cat studies/2913/out/build.exit)" = 1 && grep -q 'nxDecode redeclared' studies/2913/out/build.txt; then
 if ! test -s /workspace/scratch/59970b1bf780/zs-rans2912/manifest.json; then
  if ! test -s /workspace/scratch/59970b1bf780/zs-htscodecs2897/libhtscodecs-reference.so; then
   python studies/2897/fetch.py /workspace/scratch/59970b1bf780/zs-htscodecs2897
   bash studies/2897/build-reference.sh /workspace/scratch/59970b1bf780/zs-htscodecs2897
  fi
  python studies/2912/make-profiles.py /workspace/scratch/59970b1bf780/zs-cram2894 /workspace/scratch/59970b1bf780/zs-htscodecs2897 studies/2897/out/result.json /workspace/scratch/59970b1bf780/zs-rans2912 >/dev/null
 fi
 resumeLast 2914 ref '^TestBacklogNativeNx16Decode2913$'
else
 resumeLast 2913 ref '^TestBacklogNativeNx16Decode2913$'
fi
if test -f studies/2914/out/qualification.exit && test "$(cat studies/2914/out/qualification.exit)" = 0 && ! test -f studies/2916/out/qualification.exit; then
 terminal=0
 for phase in build panel producer-update race-build race; do
  if test -f "studies/2916/out/$phase.exit" && test "$(cat "studies/2916/out/$phase.exit")" != 0; then terminal=1; fi
 done
 if test "$terminal" = 0; then
  if test -d studies/2916/out; then mv studies/2916/out "studies/2916/out-interrupted-$(date -u +%Y%m%dT%H%M%S)"; fi
  bash recovery-support/run-2916-after-2903.sh || true
 fi
fi
if ! test -s /workspace/scratch/59970b1bf780/zs-tiledb2918/tiledb/__init__.py; then
 python studies/2918/fetch-tiledb.py /workspace/scratch/59970b1bf780/zs-tiledb2918
fi
if ! test -d /workspace/scratch/59970b1bf780/zs-tiledb-history2918/dense; then
 PYTHONPATH=/workspace/scratch/59970b1bf780/zs-tiledb2918 python studies/2918/tiledb-history.py /workspace/scratch/59970b1bf780/zs-b2nd2550-npy/map-old-2.npy /workspace/scratch/59970b1bf780/zs-tiledb-history2918 >/dev/null
fi
if ! test -f studies/2919/out/qualification.exit; then
 if test -d /workspace/scratch/59970b1bf780/zs-tiledb-native2919; then mv /workspace/scratch/59970b1bf780/zs-tiledb-native2919 "/workspace/scratch/59970b1bf780/zs-tiledb-native2919-interrupted-$(date -u +%Y%m%dT%H%M%S)"; fi
 resumeLast 2919 ref '^TestBacklogNativeTileDBGeneration2919$'
fi
if test -f studies/2919/out/qualification.exit && test "$(cat studies/2919/out/qualification.exit)" = 0 && ! test -s studies/2919/out/external.json; then
 PYTHONPATH=/workspace/scratch/59970b1bf780/zs-tiledb2918 python studies/2919/verify.py /workspace/scratch/59970b1bf780/zs-tiledb-native2919 studies/2918/out/result.json >studies/2919/out/external.json
fi
if ! test -s studies/2920/out/result.json; then
 PYTHONPATH=/workspace/scratch/59970b1bf780/zs-tiledb2918 python studies/2920/tiledb-lifecycle.py /workspace/scratch/59970b1bf780/zs-tiledb-history2918 /workspace/scratch/59970b1bf780/zs-tiledb-lifecycle2920 >studies/2920/out/result.json
fi
if test -f studies/2919/out/panel.exit && test "$(cat studies/2919/out/panel.exit)" != 0; then
 if ! test -f studies/2921/out/qualification.exit && test -d /workspace/scratch/59970b1bf780/zs-tiledb-native2921; then mv /workspace/scratch/59970b1bf780/zs-tiledb-native2921 "/workspace/scratch/59970b1bf780/zs-tiledb-native2921-interrupted-$(date -u +%Y%m%dT%H%M%S)"; fi
 resumeLast 2921 ref '^TestBacklogNativeTileDBGeneration2919$'
 if test -f studies/2921/out/qualification.exit && test "$(cat studies/2921/out/qualification.exit)" = 0 && ! test -s studies/2921/out/external.json; then
  PYTHONPATH=/workspace/scratch/59970b1bf780/zs-tiledb2918 python studies/2921/verify.py /workspace/scratch/59970b1bf780/zs-tiledb-native2921 studies/2918/out/result.json >studies/2921/out/external.json
 fi
fi
if ! test -s studies/2922/out/result.json; then
 PYTHONPATH=/workspace/scratch/59970b1bf780/zs-tiledb2918 python studies/2922/fragment-info.py /workspace/scratch/59970b1bf780/zs-tiledb-lifecycle2920 >studies/2922/out/result.json
fi
resumeLast 2923 ref '^TestBacklogTileDBCatalog2923$'
if ! test -s studies/2924/out/result.json; then
 PYTHONPATH=/workspace/scratch/59970b1bf780/zs-tiledb2918 python studies/2924/delete-framing.py /workspace/scratch/59970b1bf780/zs-tiledb-history2918/sparse /workspace/scratch/59970b1bf780/zs-tiledb-delete2924 >studies/2924/out/result.json
fi
resumeLast 2925 ref '^TestBacklogTileDBCatalog2923$'
resumeLast 2926 ref '^TestBacklogTileDBCatalog2923$'
if test -f studies/2926/out/qualification.exit && test "$(cat studies/2926/out/qualification.exit)" = 0; then
 resumeLast 2927 native '^TestBacklogTileDBInventory2927$'
 if test -f studies/2927/out/build.exit && grep -q '"fmt" imported and not used' studies/2927/out/build.txt; then
  resumeLast 2928 native '^TestBacklogTileDBInventory2927$'
 fi
fi
if ! test -s studies/2930/out/result.json; then
 if ! test -d /workspace/scratch/59970b1bf780/zs-tiledb-generic2929; then
  PYTHONPATH=/workspace/scratch/59970b1bf780/zs-tiledb2918 python studies/2930/generic-tile.py /workspace/scratch/59970b1bf780/zs-tiledb-history2918/dense /workspace/scratch/59970b1bf780/zs-tiledb-generic2929 >studies/2930/out/result.json
 else
  PYTHONPATH=/workspace/scratch/59970b1bf780/zs-tiledb2918 python studies/2930/generic-tile.py /workspace/scratch/59970b1bf780/zs-tiledb-history2918/dense /workspace/scratch/59970b1bf780/zs-tiledb-generic2929 --reuse >studies/2930/out/result.json
 fi
fi
resumeLast 2931 ref '^TestBacklogTileDBGeneric2931$'
resumeLast 2934 ref '^TestBacklogTileDBMetadataIndex2934$'
if test -f studies/2931/out/qualification.exit && test "$(cat studies/2931/out/qualification.exit)" = 0; then
 resumeLast 2935 native '^TestBacklogTileDBGeneric2935$'
fi
if test -f studies/2935/out/build.exit && grep -q 'undefined: zlib' studies/2935/out/build.txt; then
 resumeLast 2936 native '^TestBacklogTileDBGeneric2935$'
fi
if test -f studies/2936/out/qualification.exit && test "$(cat studies/2936/out/qualification.exit)" = 0 && test -f studies/2934/out/qualification.exit && test "$(cat studies/2934/out/qualification.exit)" = 0 && ! test -f studies/2938/out/qualification.exit; then
 terminal=0
 for phase in build panel producer-update race-build race; do
  if test -f "studies/2938/out/$phase.exit" && test "$(cat "studies/2938/out/$phase.exit")" != 0; then terminal=1; fi
 done
 if test "$terminal" = 0; then
  if test -d studies/2938/out; then mv studies/2938/out "studies/2938/out-interrupted-$(date -u +%Y%m%dT%H%M%S)"; fi
  bash recovery-support/run-2938-after-2936.sh || true
 fi
fi

resumeLast 2942 ref '^TestBacklogTileDBMetadataScale2942$'
resumeLast 2944 ref '^TestBacklogSSTRestart2944$'
if test -f studies/2936/out/qualification.exit && test "$(cat studies/2936/out/qualification.exit)" = 0 && ! test -f studies/2945/out/qualification.exit; then
 terminal=0
 for phase in build panel;do
  if test -f "studies/2945/out/$phase.exit" && test "$(cat "studies/2945/out/$phase.exit")" != 0; then terminal=1;fi
 done
 if test "$terminal" = 0;then
  if test -d studies/2945/out;then mv studies/2945/out "studies/2945/out-interrupted-$(date -u +%Y%m%dT%H%M%S)";fi
  bash recovery-support/run-2945-after-2936.sh || true
 fi
fi

resumeLast 2947 native '^TestBacklogNativeSSTRestart2947$'
resumeLast 2952 native '^TestBacklogNativeTileDBAsOf2952$'
if test -f studies/2938/out/qualification.exit && test "$(cat studies/2938/out/qualification.exit)" = 0 && test -f studies/2942/out/qualification.exit && test "$(cat studies/2942/out/qualification.exit)" = 0 && ! test -f studies/2946/out/qualification.exit; then
 terminal=0
 for phase in build panel producer-update race-build race; do
  if test -f "studies/2946/out/$phase.exit" && test "$(cat "studies/2946/out/$phase.exit")" != 0; then terminal=1; fi
 done
 if test "$terminal" = 0;then
  if test -d studies/2946/out;then mv studies/2946/out "studies/2946/out-interrupted-$(date -u +%Y%m%dT%H%M%S)";fi
  bash recovery-support/run-2946-after-2938.sh || true
 fi
fi
if ! test -f studies/2954/out/qualification.exit;then
 if test -d /workspace/scratch/59970b1bf780/zs-tiledb-nativehistory2954;then mv /workspace/scratch/59970b1bf780/zs-tiledb-nativehistory2954 "/workspace/scratch/59970b1bf780/zs-tiledb-nativehistory2954-interrupted-$(date -u +%Y%m%dT%H%M%S)";fi
 resumeLast 2954 ref '^TestBacklogNativeTileDBVacuumHistory2954$'
fi
if test -f studies/2954/out/qualification.exit && test "$(cat studies/2954/out/qualification.exit)" = 0 && ! test -s studies/2954/out/external.json;then
 PYTHONPATH=/workspace/scratch/59970b1bf780/zs-tiledb2918 python studies/2954/verify.py /workspace/scratch/59970b1bf780/zs-tiledb-nativehistory2954 studies/2948/out/result.json studies/2951/out/result.json >studies/2954/out/external.json
fi
resumeLast 2955 ref '^TestBacklogTileDBExactZlib2955$'
resumeLast 2956 ref '^TestBacklogTileDBZlibNativeProxy2956$'
if test -f studies/2947/out/qualification.exit && test "$(cat studies/2947/out/qualification.exit)" = 0;then
 for n in 2957 2958;do
  if test -f "studies/$n/out/qualification.exit";then continue;fi
  terminal=0
  for phase in build panel;do
   if test -f "studies/$n/out/$phase.exit" && test "$(cat "studies/$n/out/$phase.exit")" != 0;then terminal=1;fi
  done
  if test "$terminal" = 0;then
   if test -d "studies/$n/out";then mv "studies/$n/out" "studies/$n/out-interrupted-$(date -u +%Y%m%dT%H%M%S)";fi
   bash "recovery-support/run-$n-after-2947.sh" || true
  fi
 done
fi

if test -f studies/2936/out/qualification.exit && test "$(cat studies/2936/out/qualification.exit)" = 0 && ! test -f studies/2963/out/qualification.exit;then
 terminal=0
 for phase in build panel producer-update race-build race;do
  if test -f "studies/2963/out/$phase.exit" && test "$(cat "studies/2963/out/$phase.exit")" != 0;then terminal=1;fi
 done
 if test "$terminal" = 0;then
  if test -d studies/2963/out;then mv studies/2963/out "studies/2963/out-interrupted-$(date -u +%Y%m%dT%H%M%S)";fi
  bash recovery-support/run-2963-after-2936.sh || true
 fi
fi

resumeLast 2968 native '^TestBacklogTileDBFragmentSchema2968$'

if test -f studies/2936/out/qualification.exit && test "$(cat studies/2936/out/qualification.exit)" = 0 && ! test -f studies/2975/out/qualification.exit;then
 terminal=0
 for phase in build panel producer-update race-build race;do
  if test -f "studies/2975/out/$phase.exit" && test "$(cat "studies/2975/out/$phase.exit")" != 0;then terminal=1;fi
 done
 if test "$terminal" = 0;then
  if test -d studies/2975/out;then mv studies/2975/out "studies/2975/out-interrupted-$(date -u +%Y%m%dT%H%M%S)";fi
  bash recovery-support/run-2975-after-2936.sh || true
 fi
fi

resumeLast 2983 native '^TestBacklogNativeSSTRestart(2947|Cache2958)$'
if test -f studies/2936/out/qualification.exit && test "$(cat studies/2936/out/qualification.exit)" = 0 && ! test -f studies/2982/out/qualification.exit;then
 terminal=0
 for phase in build panel producer-update race-build race;do
  if test -f "studies/2982/out/$phase.exit" && test "$(cat "studies/2982/out/$phase.exit")" != 0;then terminal=1;fi
 done
 if test "$terminal" = 0;then
  if test -d studies/2982/out && test -f studies/2982/out/build.txt;then mv studies/2982/out "studies/2982/out-interrupted-$(date -u +%Y%m%dT%H%M%S)";fi
  bash recovery-support/run-2982-after-2936.sh || true
 fi
fi
if test -f studies/2982/out/qualification.exit && test "$(cat studies/2982/out/qualification.exit)" = 0 && ! test -f studies/2984/out/qualification.exit;then
 terminal=0
 for phase in build panel;do
  if test -f "studies/2984/out/$phase.exit" && test "$(cat "studies/2984/out/$phase.exit")" != 0;then terminal=1;fi
 done
 if test "$terminal" = 0;then
  if test -d studies/2984/out;then mv studies/2984/out "studies/2984/out-interrupted-$(date -u +%Y%m%dT%H%M%S)";fi
  bash recovery-support/run-2984-after-2982.sh || true
 fi
fi

if ! test -f studies/2964/out/qualification.exit;then
 terminal=0
 for phase in build panel;do
  if test -f "studies/2964/out/$phase.exit" && test "$(cat "studies/2964/out/$phase.exit")" != 0;then terminal=1;fi
 done
 if test "$terminal" = 0;then
  if test -d /workspace/scratch/59970b1bf780/zs-tiledb-group-native2964;then mv /workspace/scratch/59970b1bf780/zs-tiledb-group-native2964 "/workspace/scratch/59970b1bf780/zs-tiledb-group-native2964-interrupted-$(date -u +%Y%m%dT%H%M%S)";fi
  if test -d studies/2964/out;then mv studies/2964/out "studies/2964/out-interrupted-$(date -u +%Y%m%dT%H%M%S)";fi
  bash recovery-support/run-2964-reference.sh || true
 fi
fi
if test -f studies/2964/out/qualification.exit && test "$(cat studies/2964/out/qualification.exit)" = 0 && ! test -s studies/2964/out/external.json;then
 PYTHONPATH=/workspace/scratch/59970b1bf780/zs-tiledb2918 python studies/2964/verify.py /workspace/scratch/59970b1bf780/zs-tiledb-group-native2964 studies/2959/out/result.json studies/2918/out/result.json >studies/2964/out/external.json
fi
if test -f studies/2975/out/qualification.exit && test "$(cat studies/2975/out/qualification.exit)" = 0 && ! test -f studies/2980/out/qualification.exit;then
 terminal=0
 for phase in build panel producer-update race-build race;do
  if test -f "studies/2980/out/$phase.exit" && test "$(cat "studies/2980/out/$phase.exit")" != 0;then terminal=1;fi
 done
 if test "$terminal" = 0;then
  if test -d studies/2980/out;then mv studies/2980/out "studies/2980/out-interrupted-$(date -u +%Y%m%dT%H%M%S)";fi
  bash recovery-support/run-2980-after-2975.sh || true
 fi
fi

resumeLast 2991 ref '^TestBacklogNativeTileDBDenseTiles2991$'
resumeLast 2997 ref '^TestBacklogNativeTileDBSparseTiles2997$'
if test -f studies/2975/out/qualification.exit && test "$(cat studies/2975/out/qualification.exit)" = 0 && test -f studies/2991/out/qualification.exit && test "$(cat studies/2991/out/qualification.exit)" = 0 && ! test -f studies/2993/out/qualification.exit;then
 terminal=0
 for phase in build panel producer-update race-build race;do
  if test -f "studies/2993/out/$phase.exit" && test "$(cat "studies/2993/out/$phase.exit")" != 0;then terminal=1;fi
 done
 if test "$terminal" = 0;then
  if test -d studies/2993/out;then mv studies/2993/out "studies/2993/out-interrupted-$(date -u +%Y%m%dT%H%M%S)";fi
  bash recovery-support/run-2993-after-2975.sh || true
 fi
fi
if test -f studies/2975/out/qualification.exit && test "$(cat studies/2975/out/qualification.exit)" = 0 && ! test -f studies/2999/out/qualification.exit;then
 terminal=0
 for phase in build panel producer-update race-build race;do
  if test -f "studies/2999/out/$phase.exit" && test "$(cat "studies/2999/out/$phase.exit")" != 0;then terminal=1;fi
 done
 if test "$terminal" = 0;then
  if test -d studies/2999/out;then mv studies/2999/out "studies/2999/out-interrupted-$(date -u +%Y%m%dT%H%M%S)";fi
  bash recovery-support/run-2999-after-2975.sh || true
 fi
fi
resumeLast 3006 ref '^TestBacklogNativeTileDBSparseHistory3006$'
resumeLast 3012 ref '^TestBacklogNativeTileDBVarNullable3012$'
if ! test -f studies/3014/out/qualification.exit;then
 terminal=0
 for n in 2975 2997 3006 3012;do if ! test -f studies/$n/out/qualification.exit || test "$(cat studies/$n/out/qualification.exit)" != 0;then terminal=1;fi;done
 for phase in build panel producer-update race-build race;do if test -f "studies/3014/out/$phase.exit" && test "$(cat "studies/3014/out/$phase.exit")" != 0;then terminal=1;fi;done
 if test "$terminal" = 0;then
  if test -d studies/3014/out;then mv studies/3014/out "studies/3014/out-interrupted-$(date -u +%Y%m%dT%H%M%S)";fi
  bash recovery-support/run-3014-after-2975-large.sh || true
 fi
fi
resumeLast 3023 ref '^TestBacklogNativeTileDBFilterPanel3023$'
resumeLast 3028 ref '^TestBacklogNativeTileDBDoubleDelta3028$'
if test -f studies/2999/out/qualification.exit && test "$(cat studies/2999/out/qualification.exit)" = 0 && ! test -f studies/3029/out/qualification.exit;then
 terminal=0
 for phase in build panel producer-update race-build race;do if test -f "studies/3029/out/$phase.exit" && test "$(cat "studies/3029/out/$phase.exit")" != 0;then terminal=1;fi;done
 if test "$terminal" = 0;then if test -d studies/3029/out;then mv studies/3029/out "studies/3029/out-interrupted-$(date -u +%Y%m%dT%H%M%S)";fi;bash recovery-support/run-3029-after-2999.sh || true;fi
fi
if test -f studies/2982/out/qualification.exit && test "$(cat studies/2982/out/qualification.exit)" = 0 && ! test -f studies/3030/out/qualification.exit;then
 terminal=0
 for phase in build panel;do if test -f "studies/3030/out/$phase.exit" && test "$(cat "studies/3030/out/$phase.exit")" != 0;then terminal=1;fi;done
 if test "$terminal" = 0;then if test -d studies/3030/out;then mv studies/3030/out "studies/3030/out-interrupted-$(date -u +%Y%m%dT%H%M%S)";fi;bash recovery-support/run-3030-after-2982.sh || true;fi
fi
resumeLast 3035 ref '^TestBacklogNativeTileDBDoubleDeltaThreshold3035$'
if test -f studies/3014/out/qualification.exit && test "$(cat studies/3014/out/qualification.exit)" = 0 && ! test -f studies/3048/out/qualification.exit;then
 terminal=0
 for phase in build panel producer-update race-build race;do if test -f "studies/3048/out/$phase.exit" && test "$(cat "studies/3048/out/$phase.exit")" != 0;then terminal=1;fi;done
 if test "$terminal" = 0;then if test -d studies/3048/out;then mv studies/3048/out "studies/3048/out-interrupted-$(date -u +%Y%m%dT%H%M%S)";fi;bash recovery-support/run-3048-after-2975.sh || true;fi
fi
resumeLast 3040 ref '^TestBacklogNativeTileDBTypedFilter3040$'
if test -f studies/2975/out/qualification.exit && test "$(cat studies/2975/out/qualification.exit)" = 0 && ! test -f studies/3045/out/qualification.exit;then
 terminal=0
 for phase in build panel producer-update race-build race;do if test -f "studies/3045/out/$phase.exit" && test "$(cat "studies/3045/out/$phase.exit")" != 0;then terminal=1;fi;done
 if test "$terminal" = 0;then if test -d studies/3045/out;then mv studies/3045/out "studies/3045/out-interrupted-$(date -u +%Y%m%dT%H%M%S)";fi;bash recovery-support/run-3045-after-2975.sh || true;fi
fi
resumeLast 3058 ref '^TestBacklogNativeTileDBRawFrameHistory3058$'
if test -f studies/2975/out/qualification.exit && test "$(cat studies/2975/out/qualification.exit)" = 0 && ! test -f studies/3059/out/qualification.exit;then
 terminal=0
 for phase in build panel producer-update race-build race;do if test -f "studies/3059/out/$phase.exit" && test "$(cat "studies/3059/out/$phase.exit")" != 0;then terminal=1;fi;done
 if test "$terminal" = 0;then if test -d studies/3059/out;then mv studies/3059/out "studies/3059/out-interrupted-$(date -u +%Y%m%dT%H%M%S)";fi;bash recovery-support/run-3059-after-2975.sh || true;fi
fi
if ! test -f studies/3061/out/qualification.exit;then
 terminal=0
 for n in 3048 3023 3028 3035 3040;do if ! test -f studies/$n/out/qualification.exit || test "$(cat studies/$n/out/qualification.exit)" != 0;then terminal=1;fi;done
 for phase in build panel producer-update race-build race;do if test -f "studies/3061/out/$phase.exit" && test "$(cat "studies/3061/out/$phase.exit")" != 0;then terminal=1;fi;done
 if test "$terminal" = 0;then
  # Oracle receipts live in out; preserve them before moving interrupted native evidence.
  mkdir -p studies/3061/oracle-recovery;for f in studies/3061/out/oracle*;do if test -f "$f";then cp "$f" studies/3061/oracle-recovery/;fi;done
  if test -d studies/3061/out;then mv studies/3061/out "studies/3061/out-interrupted-$(date -u +%Y%m%dT%H%M%S)";fi
  mkdir -p studies/3061/out;cp studies/3061/oracle-recovery/oracle* studies/3061/out/
  bash recovery-support/run-3061-after-3048.sh || true
 fi
fi
resumeLast 3066 ref '^TestBacklogNativeTileDBDeclaredFrameHistory3066$'
resumeLast 3069 native '^TestBacklogNativeTIFFPhysical3069$'
resumeLast 3070 ref '^TestBacklogNativeTIFFDecode3070$'
resumeLast 3072 ref '^TestBacklogNativeCOGDeclaredBlockSharing3072$'
if test -f studies/3069/out/qualification.exit && test "$(cat studies/3069/out/qualification.exit)" = 0 && ! test -f studies/3078/out/qualification.exit;then
 terminal=0
 for phase in build panel producer-update race-build race;do if test -f "studies/3078/out/$phase.exit" && test "$(cat "studies/3078/out/$phase.exit")" != 0;then terminal=1;fi;done
 if test "$terminal" = 0;then if test -d studies/3078/out;then mv studies/3078/out "studies/3078/out-interrupted-$(date -u +%Y%m%dT%H%M%S)";fi;bash recovery-support/run-3078-after-3069.sh || true;fi
fi
resumeLast 3080 native '^TestBacklogNativeTileDBGenericCuts3080$'
resumeLast 3081 ref '^TestBacklogNativeTIFFPlanarStripDecode3081$'
resumeLast 3085 native '^TestBacklogNativeTileDBGenericCuts3080$'
if test -f studies/3069/out/qualification.exit && test "$(cat studies/3069/out/qualification.exit)" = 0 && ! test -f studies/3082/out/qualification.exit;then
 terminal=0
 for phase in build panel producer-update race-build race;do if test -f "studies/3082/out/$phase.exit" && test "$(cat "studies/3082/out/$phase.exit")" != 0;then terminal=1;fi;done
 if test "$terminal" = 0;then if test -d studies/3082/out;then mv studies/3082/out "studies/3082/out-interrupted-$(date -u +%Y%m%dT%H%M%S)";fi;bash recovery-support/run-3082-after-3069.sh || true;fi
fi
resumeLast 3087 native '^TestBacklogNativeTIFFPrefixCuts3087$'
for pair in '3088 3069' '3089 3078' '3091 3085' '3095 3069';do
 read -r n base <<< "$pair"
 if test -f studies/$base/out/qualification.exit && test "$(cat studies/$base/out/qualification.exit)" = 0 && ! test -f studies/$n/out/qualification.exit;then
 terminal=0;for phase in build panel producer-update race-build race;do if test -f "studies/$n/out/$phase.exit" && test "$(cat "studies/$n/out/$phase.exit")" != 0;then terminal=1;fi;done
 if test "$terminal" = 0;then if test -d studies/$n/out;then mv studies/$n/out "studies/$n/out-interrupted-$(date -u +%Y%m%dT%H%M%S)";fi;bash recovery-support/run-$n-after-$base.sh || true;fi
 fi
done
resumeLast 3094 native '^TestBacklogNativeTIFFPrefixCuts3087$'
for pair in '3102 3078' '3101 3102';do
 read -r n base <<< "$pair"
 if test -f studies/$base/out/qualification.exit && test "$(cat studies/$base/out/qualification.exit)" = 0 && ! test -f studies/$n/out/qualification.exit;then
 terminal=0;for phase in build panel producer-update race-build race;do if test -f "studies/$n/out/$phase.exit" && test "$(cat "studies/$n/out/$phase.exit")" != 0;then terminal=1;fi;done
 if test "$terminal" = 0;then if test -d studies/$n/out;then mv studies/$n/out "studies/$n/out-interrupted-$(date -u +%Y%m%dT%H%M%S)";fi;bash recovery-support/run-$n-after-$base.sh || true;fi
 fi
done
if ! test -f studies/3103/out/qualification.exit;then bash recovery-support/run-3103-native.sh || true;fi
for pair in '3104 3069' '3109 3104';do
 read -r n base <<< "$pair"
 if test -f studies/$base/out/qualification.exit && test "$(cat studies/$base/out/qualification.exit)" = 0 && ! test -f studies/$n/out/qualification.exit;then
 terminal=0;for phase in build panel producer-update race-build race;do if test -f "studies/$n/out/$phase.exit" && test "$(cat "studies/$n/out/$phase.exit")" != 0;then terminal=1;fi;done
 if test "$terminal" = 0;then if test -d studies/$n/out;then mv studies/$n/out "studies/$n/out-interrupted-$(date -u +%Y%m%dT%H%M%S)";fi;bash recovery-support/run-$n-after-$base.sh || true;fi
 fi
done
if ! test -f studies/3112/out/qualification.exit || test "$(cat studies/3112/out/qualification.exit)" != 0;then bash recovery-support/run-3112-native.sh || true;fi
if test -f studies/3094/out/qualification.exit && test "$(cat studies/3094/out/qualification.exit)" = 0 && ! test -f studies/3113/out/qualification.exit;then
 terminal=0;for phase in build panel race-build race;do if test -f "studies/3113/out/$phase.exit" && test "$(cat "studies/3113/out/$phase.exit")" != 0;then terminal=1;fi;done
 if test "$terminal" = 0;then if test -d studies/3113/out;then mv studies/3113/out "studies/3113/out-interrupted-$(date -u +%Y%m%dT%H%M%S)";fi;bash recovery-support/run-3113-after-3094.sh || true;fi
fi
if test -f studies/3069/out/qualification.exit && test "$(cat studies/3069/out/qualification.exit)" = 0 && ! test -f studies/3117/out/qualification.exit;then
 terminal=0;for phase in build panel producer-update race-build race;do if test -f "studies/3117/out/$phase.exit" && test "$(cat "studies/3117/out/$phase.exit")" != 0;then terminal=1;fi;done
 if test "$terminal" = 0;then if test -d studies/3117/out;then mv studies/3117/out "studies/3117/out-interrupted-$(date -u +%Y%m%dT%H%M%S)";fi;bash recovery-support/run-3117-after-3069.sh || true;fi
fi
resumeLast 3121 ref '^TestBacklogNativeGeoParquetFooter3121$'
if test -f studies/3121/out/qualification.exit && test "$(cat studies/3121/out/qualification.exit)" = 0 && ! test -f studies/3124/out/qualification.exit;then
 terminal=0;for phase in build panel producer-update race-build race;do if test -f "studies/3124/out/$phase.exit" && test "$(cat "studies/3124/out/$phase.exit")" != 0;then terminal=1;fi;done
 if test "$terminal" = 0;then if test -d studies/3124/out;then mv studies/3124/out "studies/3124/out-interrupted-$(date -u +%Y%m%dT%H%M%S)";fi;bash recovery-support/run-3124-native.sh || true;fi
fi
if test -f studies/3103/out/qualification.exit && test "$(cat studies/3103/out/qualification.exit)" = 0 && ! test -f studies/3128/out/qualification.exit;then
 terminal=0;for phase in build panel;do if test -f "studies/3128/out/$phase.exit" && test "$(cat "studies/3128/out/$phase.exit")" != 0;then terminal=1;fi;done
 if test "$terminal" = 0;then if test -d studies/3128/out;then mv studies/3128/out "studies/3128/out-interrupted-$(date -u +%Y%m%dT%H%M%S)";fi;bash recovery-support/run-3128-after-3103.sh || true;fi
fi
resumeLast 3131 ref '^TestBacklogNativeParquetGeometryValues3131$'
resumeLast 3134 ref '^TestBacklogNativeParquetProducerCDC3134$'
resumeLast 3139 ref '^TestBacklogNativeFileReferenceEconomics3139$'
