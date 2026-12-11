#!/bin/sh
# Interleaved A/B: ab.sh A.test B.test ROUNDS BENCH-REGEX BENCHTIME [ENV-for-B]
# Each round runs A then B on the same lanes; pass A.test twice for A/A.
# Build: go test -c -o X.test . (the baseline with zeros3_df78_bench*_test.go copied in).
a=$1 b=$2 rounds=$3 re=$4 bt=$5 envb=$6
i=1
while [ "$i" -le "$rounds" ]; do
  for side in A B; do
    if [ $side = A ]; then bin=$a; e=; else bin=$b; e=$envb; fi
    env $e "$bin" -test.run '^$' -test.bench "$re" -test.benchtime "$bt" -test.benchmem 2>&1 |
      grep '^Benchmark' | sed "s/^/$side r$i /"
  done
  i=$((i+1))
done
