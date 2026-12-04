#!/usr/bin/env bash
set -euo pipefail
bin=${1:?path to lr4.test}; out=${2:?output directory}
export GOMAXPROCS=4
unset ZEROS3_LR4_FD_POLICY
mkdir -p "$out"
"$bin" -test.v -test.run '^(TestLR4|TestFB03_PackFDCacheUnit$)' > "$out/panels.log"
for policy in lru sieve fifo; do
 ZEROS3_LR4_FD_POLICY="$policy" "$bin" -test.v -test.run '^TestFB03_PackFDCache(Concurrent|Retirement|SealAndMove)$' > "$out/qualification-$policy.log"
done
for i in {1..5}; do
 printf 'round=%s\n' "$i"
 LR4_REVERSE=$((i%2==0)) "$bin" -test.run '^$' -test.bench '^BenchmarkLR4Cache$' -test.benchmem -test.benchtime=120ms
done > "$out/parallel.txt"
