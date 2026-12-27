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
reclaim(){ python - <<'PY'
from pathlib import Path
import time
for p in Path('/tmp/zs-resume/cache').glob('*/*'):
 try:
  s=p.stat()
  if s.st_size>60*1024**2 and time.time()-s.st_mtime>180 and p.open('rb').read(8)==b'!<arch>\n':p.unlink()
 except FileNotFoundError:pass
PY
}
run(){
 local n=$1 kind=$2 src=$3 hash=$4 regex=$5 outname=$6 g=${7:-$guard}
 local dir="$w/studies/$n";local out="$dir/$outname";mkdir -p "$out"
 local alternate
 for alternate in "$dir/$outname"-resume-*;do
  [[ -d "$alternate" ]]||continue
  if [[ -f "$alternate/qualification.exit" ]];then
   printf '%s skip terminal resumed qualification receipt\n' "$n";return
  fi
  for f in "$alternate"/*.exit;do
   [[ -f "$f" ]]||continue
   if [[ "$(cat "$f")" != 0 ]];then
    printf '%s explicit failed resumed phase; preserve for diagnosis\n' "$n";return
   fi
  done
 done
 # A completed or failed actual attempt is immutable; a future correction
 # uses an explicit different output path. A launch lost before any phase
 # produced an exit receipt can be replayed from the same frozen candidate.
 if [[ -f "$out/qualification.exit" ]];then
  printf '%s skip terminal qualification receipt\n' "$n";return
 fi
 if compgen -G "$out/*.exit" >/dev/null;then
  for f in "$out"/*.exit;do
   if [[ "$(cat "$f")" != 0 ]];then
    printf '%s explicit failed phase; preserve and diagnose before retry\n' "$n";return
   fi
  done
  # A successful partial attempt has no verified full replay. A lost private
  # build cannot be resumed in place; replay the exact incomplete qualification
  # under a distinct output directory and preserve every prior receipt.
  outname="$outname-resume-$(date -u +%Y%m%dT%H%M%S)"
  out="$dir/$outname";mkdir -p "$out"
 fi
 reclaim
 if [[ "$kind" = native ]];then
  bash "$w/recovery-support/qualify-independent.sh" "$src" "$hash" "$dir" "$regex" "$g" "$helpers" "$out" >"$dir/$outname-launch.txt" 2>&1
 else
  bash "$w/recovery-support/qualify-reference.single-20261226T1617.sh" "$src" "$hash" "$dir" "$regex" "$helpers" "$out" >"$dir/$outname-launch.txt" 2>&1
 fi
 local rc=$?;printf '%s terminal launch status %s\n' "$n" "$rc"
}
run 2277 ref "$w/studies/2259/final/zeros3.go" f983c5526202f854af78aeb8a8194c3dd880f055 '^TestBacklogNativeStateReceiptGap2277$' out
run 2273 native "$base" "$blob" '^TestBacklogNative(LargeMerge|SmallMerge|SpoolWriter)2273$' out
run 2279 native "$base" "$blob" '^TestBacklogNativeScopedFeedIdle2279$' out
run 2268 native "$w/studies/1596/final/zeros3.go" d9b34f1d92862a75345c2494f226c239d424999f '^TestBacklogNativeOCISpool2268$' out-retry "$w/producer_guard_test.go"
run 2274 ref "$base" "$blob" '^TestBacklogCARWholeHandoff2274$' out
run 2275 ref "$base" "$blob" '^TestBacklogGenericPrefetch2275$' out
run 2276 ref "$base" "$blob" '^TestBacklogBorrowedRemoteFill2276$' out
run 2280 ref "$base" "$blob" '^TestBacklogPACEOrderedReservation2280$' out
run 2281 ref "$base" "$blob" '^TestBacklogLogDriveBoundedTail2281$' out
run 2277 ref "$w/studies/2259/final/zeros3.go" f983c5526202f854af78aeb8a8194c3dd880f055 '^TestBacklogNativeStateReceiptGap2277$' out-retry
run 2273 native "$base" "$blob" '^TestBacklogNative(LargeMerge|SmallMerge|SpoolWriter)2273$' out-retry
run 2282 ref "$base" "$blob" '^TestBacklogNativeEmptyStateVerify2282$' out-stock
run 2282 native "$base" "$blob" '^TestBacklogNativeEmptyStateVerify2282$' out
run 2283 ref "$w/studies/2279/final/zeros3.go" e1a2ee27c3d32b286745277c18d1dab7bec35f8f '^TestBacklogScopedFeedRetention2283$' out
run 2285 ref "$base" "$blob" '^TestBacklogSparseLongDescriptors2285$' out
run 2268 native "$w/studies/1596/final/zeros3.go" d9b34f1d92862a75345c2494f226c239d424999f '^TestBacklogNativeOCISpoolDiffID2268$' out-retry2 "$w/producer_guard_test.go"
run 2286 ref "$base" "$blob" '^TestBacklogOwningSectionRepack2286$' out
run 2276 ref "$base" "$blob" '^TestBacklogBorrowedRemoteFill2276$' out-retry
run 2287 native "$base" "$blob" '^TestBacklogGenericPrefetch2287$' out
run 2288 native "$base" "$blob" '^TestBacklogNativeZstdParseReach2288$' out
# Recovery-only compile reuse: skip all already attempted phases, run every
# unattempted same-owner test-only panel in its own process. No effect on live
# existing queues: caller must own the exclusive native-stage lock.
shared="$w/recovery-support/reference-batch-20261227T1249"
if [[ ! -f "$shared/build.exit" ]];then
 reclaim
 bash "$w/recovery-support/qualify-reference-batch.sh" "$base" "$blob" "$helpers" "$w/recovery-support/reference-batch-20261227T1249.tsv" "$shared" || true
fi
if [[ ! -f "$w/studies/2289/out/qualification.exit" || ! -f "$w/studies/2290/out/qualification.exit" ]];then
 shared="$w/recovery-support/reference-batch-20261227T1148"
 if [[ ! -f "$shared/build.exit" ]];then
  bash "$w/recovery-support/qualify-reference-batch.sh" "$base" "$blob" "$helpers" "$w/recovery-support/reference-batch-20261227T1148.tsv" "$shared" || true
 fi
 # Shared compile diagnostics can fail due a conflicting test-only symbol.
 # Individual fallback is only for a study with no attempted phase receipt.
 run 2289 ref "$base" "$blob" '^TestBacklogCurrentExactLongPredictor2289$' out
 run 2290 ref "$base" "$blob" '^TestBacklogRootCacheCharge2290$' out
fi
run 2291 ref "$w/studies/2273/final/zeros3.go" 57f36ebfb599c116866a903dbb8d316772ecf4e7 '^TestBacklogNativeSpoolSmallHoldout2291$' out
run 2292 ref "$base" "$blob" '^TestBacklogActualRingCopy2292$' out
run 2285 ref "$base" "$blob" '^TestBacklogSparseLongDescriptors2285$' out-retry
run 2293 native "$base" "$blob" '^TestBacklogNativeRelay2293$' out
run 2295 ref "$base" "$blob" '^TestBacklogDecodedOnlyZstd2295$' out
run 2296 ref "$base" "$blob" '^TestBacklogOwningSectionRepack2296$' out
run 2298 ref "$base" "$blob" '^TestBacklogProjectedRebaseCensus2298$' out
run 2299 ref "$base" "$blob" '^TestBacklogNativeAMRFieldRanges2299$' out
run 2301 ref "$w/studies/2287/final/zeros3.go" 1e04dca936ba352bb13993537f107f9a6e319259 '^TestBacklogGenericPrefetch2301$' out
run 2303 ref "$base" "$blob" '^TestBacklogActualRetirementOrder2303$' out
run 2304 ref "$base" "$blob" '^TestBacklogRecordScratch2304$' out
run 2305 ref "$base" "$blob" '^TestBacklogLazyRepresentationTransport2305$' out
run 2308 native "$base" "$blob" '^TestBacklogNativeContiguousRing2308$' out
run 2310 ref "$base" "$blob" '^TestBacklogVerifiedDirectoryHistogram2310$' out
run 2311 native "$base" "$blob" '^TestBacklogNamedAuthorityAvailability2311$' out
run 2312 native "$base" "$blob" '^TestBacklogNativeAvroDecodeOnly2312$' out
# Recovery-only independent reference sharing against the same exact owner;
# preserve every attempted phase, fall back to individual cases below.
newshared="$w/recovery-support/reference-batch-20261227T1309"
if [[ ! -f "$newshared/build.exit" ]];then
 reclaim
 bash "$w/recovery-support/qualify-reference-batch.sh" "$base" "$blob" "$helpers" "$w/recovery-support/reference-batch-20261227T1309.tsv" "$newshared" || true
fi
run 2313 ref "$base" "$blob" '^TestBacklogOwningSectionRepack2313$' out
run 2314 native "$base" "$blob" '^TestBacklogNativeProjectedRebase2314$' out
run 2315 native "$base" "$blob" '^TestBacklogNativeRetirementOrder2315$' out
run 2304 ref "$base" "$blob" '^TestBacklogRecordScratch2304$' out-retry
run 2316 ref "$base" "$blob" '^TestBacklogAMRPackPhysical2316$' out
run 2317 ref "$base" "$blob" '^TestBacklogActualArtifactGroup2317$' out
run 2318 ref "$base" "$blob" '^TestBacklogActualRepRootMapHint2318$' out
run 2319 ref "$base" "$blob" '^TestBacklogDependencyReceipt2319$' out
run 2320 ref "$base" "$blob" '^TestBacklogVerifiedReadCounters2320$' out
run 2321 ref "$base" "$blob" '^TestBacklogActualReadCostMap2321$' out
run 2322 ref "$base" "$blob" '^TestBacklogActualThinClosure2322$' out-corrected
run 2323 native "$base" "$blob" '^TestBacklogNativeScopedMetadata2323$' out
run 2324 ref "$base" "$blob" '^TestBacklogCompiledRestartReference2324$' out
run 2325 ref "$base" "$blob" '^TestBacklogActualCapFrontier2325$' out
run 2327 ref "$base" "$blob" '^TestBacklogNativeHDFMultiSlice2327$' out
run 2329 ref "$base" "$blob" '^TestBacklogActualIDLoad2329$' out
run 2330 ref /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogActualDecisionValue2330$' out
run 2331 ref /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogFrozenFollowManifests2331$' out
run 2332 ref /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogExactOwnIndex2332$' out
run 2333 ref /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogAMRLivePack2333$' out
run 2334 ref /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogActualDecisionMarshal2334$' out
run 2335 native /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 "^TestBacklogNativeRepRootMapHint2335$" out "$w/producer_guard231_test.go"
run 2336 native /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 "^TestBacklogNativeVerifiedCompaction2336$" out "$w/producer_guard231_test.go"
run 2337 ref /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 "^TestBacklogNativeVectorPages2337$" out
run 2338 ref /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 "^TestBacklogNativeAtompack2338$" out
run 2339 ref /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 "^TestBacklogNativeCompiledPacedCache2339$" out
run 2340 native /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 "^TestBacklogNativeConsumerID2340$" out "$w/producer_guard231_test.go"
run 2341 ref /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 "^TestBacklogActualJointFamilyCap2341$" out
run 2342 ref /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 "^TestBacklogActualStagePrefix2342$" out
run 2344 ref /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 "^TestBacklogDirectAMRAlignedIngress2344$" out
run 2345 native /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 "^TestBacklogNativeDecisionRoundBody2345$" out "$w/producer_guard231_test.go"
run 2346 ref /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 "^TestBacklogActualImmutableArrayCache2346$" out
run 2347 ref /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 "^TestBacklogNativeSpeculativeLedger2347$" out
run 2349 ref /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 "^TestBacklogActualSignedThinReplica2349$" out
run 2351 ref /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogNativeCompiledNomination2351$' out
run 2352 ref /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogNativeVectorAppend2352$' out
run 2353 native /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogNativeStateRunCache2353$' out "$w/producer_guard231_test.go"
run 2354 ref /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogNativeStateSpool2354$' out
run 2355 ref /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogNativeAMRDirectField2355$' out
run 2356 native /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogNativeConsumerFiles2356$' out "$w/producer_guard231_test.go"
run 2357 native /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogNativeConsumerReceipt2357$' out "$w/producer_guard231_test.go"
run 2359 native /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogActualImmutableArrayCache2359$' out "$w/producer_guard231_test.go"
run 2347 ref /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogNativeSpeculativeLedger2347$' out-corrected
run 2349 ref /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogActualSignedThinReplica2349$' out-corrected
run 2361 ref /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogNativeSparseSequence2361$' out
run 2354 ref /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogNativeStateSpool2354$' out-corrected
run 2363 native /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogNativeConsumerFragments2363$' out "$w/producer_guard231_test.go"
run 2364 ref /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogNativeAMRLiteralDirect2364$' out
run 2367 native /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogNativeConsumerFiles2367$' out "$w/producer_guard231_test.go"
# Distinct forward-compatibility study, official verified RC from2365/acquire.md.
rc="/workspace/scratch/59970b1bf780/zs-go128rc1"
out="$w/studies/2368/out"
if [[ ! -f "$out/qualification.exit" && -x "$rc/go/bin/go" ]];then
  flock /tmp/native-stage-0329.lock bash "$w/studies/2368/qualify-rc.sh" /tmp/zs-base231/zeros3.go "$w/producer_guard231_test.go" "$helpers" "$w/studies/2346/regression_test.go" "$rc/go/bin/go" "$rc/cache" "$out"
else
  printf '2368 skip terminal receipt or restore pinned Go1.28rc1 before forward qualification\n'
fi
run 2371 ref /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogNativeProtectedPlacement2371$' out
run 2372 ref /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogNativeProtectedPartialAggregation2372$' out
run 2349 ref /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogActualSignedThinReplica2349$' out-second
run 2376 native /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogStateQueryKeys2376$' out "$w/producer_guard231_test.go"
run 2378 ref /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogNativeCausalSparse2378$' out
run 2379 native /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogState(QueryRanges|BlockBounds)2379$' out "$w/producer_guard231_test.go"
run 2380 ref /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogStateWindowSelective2380$' out
run 2382 ref /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogNativeStateProjection2382$' out
run 2385 ref /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogNativeAnchorPageOccupancy2385$' out
run 2386 native /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogExecutableClip2386$' out "$w/producer_guard231_test.go"
run 2387 ref /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogExeRestartSpacing2387$' out
run 2388 native /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogScopedSelections2388$' out "$w/producer_guard231_test.go"
run 2389 native /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogNativePinDiagnostic2389$' out "$w/producer_guard231_test.go"
run 2391 ref /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogNativeRebaseProfile2391$' out
run 2392 ref /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogNativeSparseRouted2392$' out
run 2393 native /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogScopedOracle2393$' out "$w/producer_guard231_test.go"
run 2394 native /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogBoundedPartSignature2394$' out "$w/producer_guard231_test.go"
run 2395 ref /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogWideNativeStateRoute2395$' out
run 2397 native /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 '^TestBacklogRecallCheck2397$' out "$w/producer_guard235_test.go"
run 2385 ref /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogNativeAnchorPageOccupancy2385$' out-corrected
run 2398 native /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 '^TestBacklogRecallReuse2398$' out "$w/producer_guard235_test.go"
run 2396 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 '^TestBacklogNativeExeConditional2396$' out
run 2399 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 '^TestBacklogAtomicRecoveryNamespace2399$' out
run 2400 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 '^TestBacklogNativeRepairProofCost2400$' out
run 2401 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 '^TestBacklogScopedProtection2401$' out
run 2402 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 '^TestBacklogDenseMatcherShape2402$' out
run 2403 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 '^TestBacklogSealedJournalParity2403$' out
run 2404 native /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 '^TestBacklogExactArchiveRootCoverage2404$' out "$w/producer_guard235_test.go"
run 2405 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 '^TestBacklogDomainTypedCoverage2405$' out
run 2406 native /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 '^TestBacklogRemoteUnnamed2406$' out "$w/producer_guard235_test.go"
run 2407 native /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 '^TestBacklogRemoteSideDigest2407$' out "$w/producer_guard235_test.go"
run 2395 ref /tmp/zs-base231/zeros3.go e68faa8b5e37c816c6b4fdae4d019df7b51361c5 '^TestBacklogWideNativeStateRoute2395$' out-corrected
run 2408 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 '^TestBacklogArchiveBudgetSelection2408$' out
run 2410 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 '^TestBacklogSparseVolumeChecksum2410$' out
run 2411 native /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 '^TestBacklogPartialRecoveryCheck2411$' out "$w/producer_guard235_test.go"
run 2412 native /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 '^TestBacklogRecoveryBudgetDeclaration2412$' out "$w/producer_guard235_test.go"
run 2413 native /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 '^TestBacklogRecoveryPlanTermination2413$' out "$w/producer_guard235_test.go"
run 2414 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 '^TestBacklogExeProfileConditional2414$' out
run 2400 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 '^TestBacklogNativeRepairProofCost2400$' out-corrected
run 2415 native /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 '^TestBacklogNativeAtomicRecoveryNamespace2415$' out "$w/producer_guard235_test.go"
run 2416 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 '^TestBacklogAnchorOccupancyFilter2416$' out
run 2417 native /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 '^TestBacklogSealedJournalParityPolicy2417$' out "$w/producer_guard235_test.go"
# Resume-only same-owner reference compile group; every panel runs in a fresh process.
shared="$w/recovery-support/reference-batch-20261227T1833a"
if [[ ! -f "$shared/build.exit" ]];then
 reclaim
 bash "$w/recovery-support/qualify-reference-batch.sh" /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "$helpers" "$w/recovery-support/reference-batch-20261227T1833a.tsv" "$shared" || true
fi
run 2418 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 '^TestBacklogActualFileTreeForkScale2418$' out
run 2419 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 '^TestBacklogRemoteUnnamedRecovery2419$' out
run 2420 native /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 '^TestBacklogNativeDomainTypedCoverage2420$' out "$w/producer_guard235_test.go"
run 2421 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 '^TestBacklogProtectedSnapshotCoverage2421$' out
run 2422 native /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 '^TestBacklogSealedRemoteSidecar2422$' out "$w/producer_guard235_test.go"
run 2423 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogMediaMembership2423$" out
# Resume-only same-owner reference compile group; every panel runs in a fresh process.
shared="$w/recovery-support/reference-batch-20261227T1833b"
if [[ ! -f "$shared/build.exit" ]];then
 reclaim
 bash "$w/recovery-support/qualify-reference-batch.sh" /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "$helpers" "$w/recovery-support/reference-batch-20261227T1833b.tsv" "$shared" || true
fi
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
run 2417 native /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogSealedJournalParityPolicy2417$" out-corrected "$w/producer_guard235_test.go"
run 2439 native /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogCertifiedWorkspaceHolderEpoch2439$" out "$w/producer_guard235_test.go"
run 2440 native /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogNativeSingleSidecarRepair2440$" out "$w/producer_guard235_test.go"
run 2441 native /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogNativeSnapshotCoverage2441$" out "$w/producer_guard235_test.go"
run 2442 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogVersionStateConformance2442$" out
run 2443 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogActualIncrementalActionStages2443$" out
run 2444 native /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogNativeExperimentProvenanceDiff2444$" out "$w/producer_guard235_test.go"
run 2445 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogCausalWorkspaceRollback2445$" out
run 2446 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogRegenerableWorkspace2446$" out
run 2447 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogAtomicContinuationRecord2447$" out
run 2448 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogSnapshotLineageSlot2448$" out
run 2449 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogTelemetryActionHoldout2449$" out
run 2450 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogCausalWorkspaceAliasClosure2450$" out
run 2451 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogLargeRegenerableWorkspace2451$" out
run 2452 native /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogNativeReplicaDeclaration2452$" out "$w/producer_guard235_test.go"
run 2449 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogTelemetryActionHoldout2449$" out-corrected
run 2453 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogFreshMemoIdentity2453$" out
run 2454 native /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogNativeCausalRevert2454$" out "$w/producer_guard235_test.go"
run 2455 native /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogNativeRecoverableArtifactReceipt2455$" out "$w/producer_guard235_test.go"
run 2456 native /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogNativePoolDeclaration2456$" out "$w/producer_guard235_test.go"
run 2453 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogFreshMemoIdentity2453$" out-corrected
run 2457 native /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogNativeExplicitNoGenericForms2457$" out "$w/producer_guard235_test.go"
run 2458 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogAnchorBinding2458$" out
# 2459 is conditional; only run after 2458 actual stock binding and exact controls pass.
run 2460 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogCompactDense2460$" out
run 2461 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogHolderSequence2461$" out
run 2462 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogMigrationGroupPrice2462$" out
run 2456 native /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogNativePoolDeclaration2456$" out-corrected "$w/producer_guard235_test.go"
run 2463 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogExactArcDedup2463$" out
run 2459 native /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogAnchorBinding2458$" out "$w/producer_guard235_test.go"
run 2464 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogSplitDense2464$" out
run 2465 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogBudgetedJoint2465$" out
run 2466 native /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogNativeMigrationGroupPrice2466$" out "$w/producer_guard235_test.go"
run 2467 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogProtectedGenerationPlan2467$" out
run 2468 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogRealBinaryCacheTransition2468$" out
run 2469 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogActualFinalApplyIndexes2469$" out
run 2470 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogSteppedCompact2470$" out
run 2464 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogSplitDense2464$" out-corrected
run 2471 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogStrictJointWalk2471$" out
run 2472 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogCausalAnchorCost2472$" out
run 2473 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogActualRemoteColdStage2473$" out
run 2474 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogProtectedGenerationPlan2474$" out
run 2475 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogRingLocalRepair2475$" out
run 2476 native /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogNativeStepped(Planning|Cache)2476$" out "$w/producer_guard235_test.go"
run 2477 ref /tmp/zs-base235/zeros3.go 1baf52aba7b0f17a40d9b176629462465becff13 "^TestBacklogNativeRank2477$" out
