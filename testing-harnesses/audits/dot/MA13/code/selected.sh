#!/usr/bin/env bash
set -euo pipefail
repo=$(realpath "$1"); go=$(realpath "$2"); work=$(realpath -m "$3")
here=$(cd "$(dirname "$0")" && pwd)
pin=923d85ad260e35c603cdb0a66255267dc7682605
export GOMAXPROCS=4
pattern='^Test(MA13|ListObjectsV2|VHost|DeleteObjects|FB04_DeleteObjectsSyncCount|FB02_(MultipartChecksums|DeleteObjectsBodyChecksum)|DF4(OverlayChargePinnedReader|VerifiedTierLimits|RangeReuseTracksSignedRevision)|DF26(SpaceGateAdmission|SpaceGateConcurrent|SlotGate)|P2_ConditionalAndVersionSemanticsWithWarmCache|P1B_GroupCommit_ConditionalCreateRace)'
mkdir -p "$work"
git -C "$repo" worktree add -q --detach "$work/engine" "$pin"
cd "$work/engine"
cp "$here"/ma13{,_concurrent}_test.go .
{
  "$go" version
  sha256sum zeros3.go
  for p in "$here"/../patches/{composite,delete,listparse}.patch "$here"/../alternatives/{cursor-short,verified-pinned}.patch; do
    git apply --check "$p"; git apply "$p"; sha256sum "$p" | cut -d' ' -f1
  done
  sha256sum zeros3.go
  "$go" test -c -o "$work/final.test" .
  "$work/final.test" -test.v -test.timeout=5m -test.run "$pattern"
} > "$work/final.log" 2>&1
"$go" test -race -count=3 -timeout=3m -v -run '^TestMA13(ConcurrentDeleteGroups|SignedList|Verified)$' zeros3.go ma13_test.go ma13_concurrent_test.go > "$work/race.log" 2>&1
