#!/bin/bash
# Interleaved A/B: ab.sh A.test B.test ROUNDS BENCH BENCHTIME STORE...
# Each round runs A then B (order alternates) on every store.
a=$1 b=$2 rounds=$3 bench=$4 bt=$5; shift 5
for r in $(seq "$rounds"); do
  for st in "$@"; do
    order="$a $b"; [ $((r % 2)) = 0 ] && order="$b $a"
    for bin in $order; do
      ZEROS3_DF69_STORE=$st $bin -test.run xxx -test.bench "$bench" -test.benchtime "$bt" 2>/dev/null |
        awk -v bin="$(basename $bin)" -v st="$(basename $st)" -v r=$r '/^Benchmark/{print r, st, bin, $1, $3, $5, $7}'
    done
  done
done
