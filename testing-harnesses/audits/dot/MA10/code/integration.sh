#!/usr/bin/env bash
set -euo pipefail
repo=$1; go=$2; scratch=$3; shift 3
here=$(cd "$(dirname "$0")" && pwd)
pin=133703d6d8a8d7c6c6eccf4218b88877ae15ab36
export GOMAXPROCS=4
mkdir -p "$scratch/raw"
w="$scratch/ma10-integration"
git -C "$repo" worktree add -q --detach "$w" "$pin"
(
 cd "$w"
 printf 'stack='; printf ' %s' "$@"; printf '\n'
 for v; do
  patch="$here/../patches/$v.patch"
  git apply --check "$patch"
  git apply "$patch"
 done
 sha256sum zeros3.go
 cp "$here/ma10_test.go" .
 "$go" test -c -o "$scratch/integration.test"
 sha256sum "$scratch/integration.test" | cut -d' ' -f1
 "$scratch/integration.test" -test.timeout=3m -test.v -test.run '^(TestMA10MergeAndSeek|TestMA10MetadataAndBinding|TestNamespaceGenerationAgainstModel|TestNamespaceGenerationOpensLazily|TestNamespaceGenerationHashChain|TestNamespaceConsolidationFailureKeepsState|TestFB09MetadataPagesMatchCheckpoint|TestFB09MetadataPageCanonicalOrderAndLimit|TestFB09MetadataBranchGolden|TestFB09MetadataLeafGolden|TestListObjectsV2_(LexicalOrderingAndUnicode|PaginationNoDuplicateOrSkipWithDelimiter))$'
)> "$scratch/raw/integration.log" 2>&1
