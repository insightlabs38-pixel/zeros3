#!/usr/bin/env bash
set -euo pipefail
repo=$(realpath "$1"); go=$(realpath "$2"); work=$(realpath -m "$3")
here=$(cd "$(dirname "$0")" && pwd)
pin=133703d6d8a8d7c6c6eccf4218b88877ae15ab36
export GOMAXPROCS=4
pattern='^Test(MA13|ListObjectsV2|VHost|DeleteObjects|FB04_DeleteObjectsSyncCount|FB02_(MultipartChecksums|DeleteObjectsBodyChecksum)|DF4(OverlayChargePinnedReader|VerifiedTierLimits|RangeReuseTracksSignedRevision)|DF26(SpaceGateAdmission|SpaceGateConcurrent|SlotGate)|P2_ConditionalAndVersionSemanticsWithWarmCache|P1B_GroupCommit_ConditionalCreateRace)'
mkdir -p "$work"
git -C "$repo" worktree add -q --detach "$work/engine" "$pin"
cd "$work/engine"
cp "$here"/ma13{,_concurrent}_test.go .
for side in base stack; do
  if [[ "$side" == stack ]]; then
    for p in "$here"/../patches/*.patch; do git apply --check "$p"; git apply "$p"; done
  fi
  {
    "$go" version
    sha256sum zeros3.go
    "$go" test -c -o "$work/suite.test" .
    "$work/suite.test" -test.v -test.timeout=5m -test.run "$pattern"
  } > "$work/$side.log" 2>&1
done
