#!/usr/bin/env bash
set -euo pipefail
export GOMAXPROCS=4
bin=$1; dir=$2
for i in {1..5}; do
 variants=(base depth8 long8 long16)
 if ((i%2==0)); then variants=(long16 long8 depth8 base); fi
 for v in "${variants[@]}"; do
  printf 'pair=%s version=%s\n' "$i" "$v"
  "$bin/lr5-$v.test" -test.run '^$' -test.bench '^BenchmarkLR5NativeMatch$' -test.benchmem -test.benchtime=90ms
 done
done > "$dir/bench.txt"
