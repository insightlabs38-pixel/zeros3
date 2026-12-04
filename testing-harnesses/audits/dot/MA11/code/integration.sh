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
 cp "$here/ma11_test.go" .
 "$go" test -c -o "$scratch/integration.test"
 sha256sum "$scratch/integration.test" | cut -d' ' -f1
 "$scratch/integration.test" -test.timeout=4m -test.v -test.run '^(TestMA11.*|TestNamespaceGeneration(BlockHashes|HashChain)|TestNamespaceCheckpointCompactHistoryAndLegacyFallback|TestNamespaceCheckpointMatchesHistoryMultipartAndTail|TestP3_FastJournalDecodeMatchesJSON|TestPrune_(ApplyBatchedFramesMatchReplay|DryRunMakesNoChange|DeletedBucketHistoryIsPruneable)|TestP1B_GroupCommit_.*|TestP1C_GroupCommitSharesOneWriteAndFsync|TestFB10JournalBinUpgradeReplay)$'
)> "$scratch/raw/integration.log" 2>&1
