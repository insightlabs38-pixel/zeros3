#!/usr/bin/env bash
set -euo pipefail
repo=$1; go=$2; scratch=$3; mode=${4:-test}
here=$(cd "$(dirname "$0")" && pwd)
pin=133703d6d8a8d7c6c6eccf4218b88877ae15ab36
export GOMAXPROCS=4
mkdir -p "$scratch/raw" "$scratch/bin"
for v in base iter merge metakey genbuf; do
 w="$scratch/ma10-$v"
 git -C "$repo" worktree add --quiet --detach "$w" "$pin"
 (
   cd "$w"
   if [[ $v != base ]]; then
    p="$here/../patches/$v.patch"
    if [[ $mode == prepare ]]; then
     python3 "$here/variants.py" "$v"
     "$(dirname "$go")/gofmt" -w zeros3.go
     git diff -- zeros3.go > "$p"
    else
     git apply --check "$p"; git apply "$p"
    fi
   fi
   sha256sum zeros3.go
   if [[ $mode != prepare ]]; then
    cp "$here/ma10_test.go" .
    if [[ $mode == focus ]]; then
     "$go" test -c -o "$scratch/bin/ma10-$v.test" zeros3.go ma10_test.go
     "$scratch/bin/ma10-$v.test" -test.timeout=3m -test.v -test.run '^TestMA10'
    else
    "$go" test -c -o "$scratch/bin/ma10-$v.test"
    "$scratch/bin/ma10-$v.test" -test.timeout=3m -test.v -test.run '^(TestMA10MergeAndSeek|TestMA10MetadataAndBinding|TestNamespaceGenerationAgainstModel|TestNamespaceGenerationOpensLazily|TestNamespaceConsolidationFailureKeepsState|TestFB09MetadataPagesMatchCheckpoint|TestFB09MetadataPageCanonicalOrderAndLimit|TestFB09MetadataBranchGolden|TestFB09MetadataLeafGolden|TestListObjectsV2_(LexicalOrderingAndUnicode|PaginationNoDuplicateOrSkipWithDelimiter))$'
    fi
   fi
 ) > "$scratch/raw/qual-$v.log" 2>&1
done
if [[ $mode == prepare ]]; then exit; fi
for var in iter merge metakey genbuf; do
 case "$var" in iter|merge) regex='^BenchmarkMA10View$';; metakey) regex='^BenchmarkMA10Metadata$';; genbuf) regex='^BenchmarkMA10Generation$';; esac
 for pair in {1..5}; do
  order=(base "$var")
  if ((pair%2==0)); then order=("$var" base); fi
  for v in "${order[@]}"; do
   printf 'lane=%s pair=%s version=%s\n' "$var" "$pair" "$v"
   "$scratch/bin/ma10-$v.test" -test.run '^$' -test.bench "$regex" -test.benchtime=110ms -test.benchmem
  done
 done > "$scratch/raw/$var.txt"
done
python3 "$here/summarize.py" "$scratch/raw" > "$scratch/raw/summary.tsv"
