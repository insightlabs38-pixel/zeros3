#!/usr/bin/env bash
set -euo pipefail
scratch=$1
export GOMAXPROCS=4
shift
variants=("$@")
if (("${#variants[@]}" == 0)); then variants=(buffer borrow compare keys wide); fi
for var in "${variants[@]}"; do
 case "$var" in
 buffer|borrow) regex='^BenchmarkMA9(Replay|SharedOpen)$';;
 compare|keys|wide) regex='^BenchmarkMA9Page$';;
 esac
 for pair in {1..5}; do
  order=(base "$var")
  if (( pair%2==0 )); then order=("$var" base); fi
  for v in "${order[@]}"; do
   printf 'lane=%s pair=%s version=%s\n' "$var" "$pair" "$v"
   "$scratch/bin/ma9-$v.test" -test.run '^$' -test.bench "$regex" -test.benchmem -test.benchtime=120ms
  done
 done > "$scratch/raw/$var.txt"
done
