#!/usr/bin/env bash
set -euo pipefail
repo=$1; go=$2; scratch=$3; shift 3
here=$(cd "$(dirname "$0")" && pwd)
pin=133703d6d8a8d7c6c6eccf4218b88877ae15ab36
export GOMAXPROCS=4
mkdir -p "$scratch/raw"
w="$scratch/engine"
git -C "$repo" worktree add -q --detach "$w" "$pin"
(
 cd "$w"
 printf 'stack='; printf ' %s' "$@"; printf '\n'
 for v; do
   p="$here/../patches/$v.patch"
   git apply --check "$p"; git apply "$p"
 done
 sha256sum zeros3.go
 cp "$here/ma12_test.go" "$here/ma12_signed_test.go" .
 "$go" test -c -o "$scratch/integration.test"
 sha256sum "$scratch/integration.test" | cut -d' ' -f1
 "$scratch/integration.test" -test.timeout=4m -test.v -test.run '^(TestMA12(HistoryOrdering|ListOwnership|SerializationParity)|TestListObjectsV2_.*|TestPrune_(SelectTable|ApplyBatchedFramesMatchReplay|DryRunMakesNoChange)|TestSigV4_(CanonicalURI|CanonicalQuery|CanonicalQueryExcludingSignature)|TestPresignAuth_(ValidAccepted|ValidPUTAccepted|TrickyPathsAccepted|ExactExpiryBoundaryAccepted)|TestPresign_(GeneratedURLPassesServerVerifier|TrickyKeysRoundTripThroughServerVerifier)|TestPayloadMode_PresignedBehaviorUnchanged)$'
)> "$scratch/raw/integration.log" 2>&1
