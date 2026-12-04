#!/usr/bin/env bash
set -euo pipefail
bin=${1:?path to lr3.test}; out=${2:?output directory}
export GOMAXPROCS=4
mkdir -p "$out"
"$bin" -test.v -test.run '^TestLR3' > "$out/holdout-qual.log"
for i in {1..3}; do
  printf 'round=%s\n' "$i"
  LR3_REVERSE=$((i%2==0)) "$bin" -test.run '^$' -test.bench '^BenchmarkLR3Holdout$' -test.benchmem -test.benchtime=125ms
done > "$out/holdout.txt"
