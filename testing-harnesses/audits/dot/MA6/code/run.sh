#!/usr/bin/env bash
set -euo pipefail
repo=$(realpath "$1"); go=$(realpath "$2"); mkdir -p "$3"; scratch=$(realpath "$3")
here=$(cd "$(dirname "$0")" && pwd)
export GOMAXPROCS=4
pin=133703d6d8a8d7c6c6eccf4218b88877ae15ab36
mkdir -p "$scratch/raw"
for v in base repeat prices horizon fd matches; do
 w="$scratch/ma6-$v"
 git -C "$repo" worktree add --detach "$w" "$pin"
 (
  cd "$w"
  if [[ $v != base ]]; then git apply --check "$here/../patches/$v.patch"; git apply "$here/../patches/$v.patch"; fi
  cp "$here/ma6_probe_test.go" .
  "$go" test -c -o "$scratch/ma6-$v.test"
  "$scratch/ma6-$v.test" -test.v -test.run '^(TestMA6Receipts$|TestDF29EncoderBlocksIndependent$|TestDF29ParallelBlockDecode$|TestFB03_PackFDCache(Unit|Concurrent)$)' > "$scratch/raw/qual-$v.log"
  grep -o 'receipt .*' "$scratch/raw/qual-$v.log" > "$scratch/raw/codec-$v.txt"
  cmp "$scratch/raw/codec-base.txt" "$scratch/raw/codec-$v.txt"
  if [[ $v != base ]]; then bash "$here/ab.sh" "$scratch" "$scratch/raw" "$v"; fi
 )
done
python3 "$here/summarize.py" "$scratch/raw" > "$scratch/raw/summary.tsv"
