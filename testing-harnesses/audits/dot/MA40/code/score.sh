#!/bin/bash
set -euo pipefail
# Run from MA40 scratch with named variants compiled and fixture paths set.
export GOMAXPROCS=3 MA40_HOLDOUT=1
: "${LR28_FIXTURES:?set LR28_FIXTURES}"
mkdir -p raw/{exact,ab}
proof='^(TestLR28ExactZstd|TestMA40Inverse|TestMA40AnchoredReplay|TestMA40Holdout|TestMA40RuntimeTableOccupancy)$'
if [[ ${MA40_SKIP_EXACT:-0} == 0 ]]; then
for v in stock eager compact seq writer known combined; do
 b="variants/$v/$v.test"
 "$b" -test.run "$proof" -test.v -test.timeout=8m >"raw/exact/$v.log"
 sed -nE 's/.*(LR28WIRE |MA40RANGE |MA40HOLDOUT )/\1/p' "raw/exact/$v.log" >"raw/exact/$v.receipt"
 cmp raw/exact/{stock,"$v"}.receipt
done
fi
TIMEFORMAT='%3U,%3S,%3R'
for v in eager compact seq writer known combined; do
 base=stock
 if [[ "$v" == compact ]]; then base=eager; fi
 for i in 1 2 3 4 5; do
  order=("$base" "$v"); if ((i%2==0)); then order=("$v" "$base"); fi
  for x in "${order[@]}"; do
   { time "variants/$x/$x.test" \
    -test.run '^$' -test.bench '^(BenchmarkLR28Native|BenchmarkMA40Replay)$/^(lua|nginx|zstd-src-fragment)$' \
    -test.benchmem -test.benchtime=2x -test.count=1 -test.cpu=3 >"raw/ab/$v.$i.$x.log"; } 2>"raw/ab/$v.$i.$x.time"
  done
 done
done
