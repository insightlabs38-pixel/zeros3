#!/usr/bin/env bash
set -euo pipefail
repo=$1; go=$2; scratch=$3; mode=${4:-focus}
here=$(cd "$(dirname "$0")" && pwd)
pin=133703d6d8a8d7c6c6eccf4218b88877ae15ab36
export GOMAXPROCS=4
mkdir -p "$scratch/raw" "$scratch/bin"
for v in base hash archtime prune commitkey; do
 w="$scratch/ma11-$v"
 git -C "$repo" worktree add -q --detach "$w" "$pin"
 (
  cd "$w"
  if [[ $v != base ]]; then
   p="$here/../patches/$v.patch"
   if [[ $mode == prepare ]]; then python3 "$here/variants.py" "$v"; "$(dirname "$go")/gofmt" -w zeros3.go; git diff -- zeros3.go > "$p"
   else git apply --check "$p"; git apply "$p"; fi
  fi
  sha256sum zeros3.go
  if [[ $mode != prepare ]]; then
   cp "$here/ma11_test.go" .
   "$go" test -c -o "$scratch/bin/ma11-$v.test" zeros3.go ma11_test.go
   "$scratch/bin/ma11-$v.test" -test.timeout=3m -test.v -test.run '^TestMA11'
  fi
 ) > "$scratch/raw/qual-$v.log" 2>&1
done
if [[ $mode == prepare ]]; then exit; fi
for var in hash archtime prune commitkey; do
 case "$var" in hash) regex='^BenchmarkMA11Hash$';; archtime) regex='^BenchmarkMA11Archived$';; prune) regex='^BenchmarkMA11Prune$';; commitkey) regex='^BenchmarkMA11Commit$';; esac
 for pair in {1..5}; do
  order=(base "$var")
  if ((pair%2==0)); then order=("$var" base); fi
  for v in "${order[@]}"; do
   printf 'lane=%s pair=%s version=%s\n' "$var" "$pair" "$v"
   "$scratch/bin/ma11-$v.test" -test.run '^$' -test.bench "$regex" -test.benchtime=100ms -test.benchmem -test.timeout=3m
  done
 done > "$scratch/raw/$var.txt"
done
python3 "$here/summarize.py" "$scratch/raw" > "$scratch/raw/summary.tsv"
