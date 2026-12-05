#!/bin/bash
set -euo pipefail
for rep in 1 2 3; do
 case "$rep" in
  1) cpu=5; modes=(base tracked density bound);;
  2) cpu=2; modes=(density bound base tracked);;
  3) cpu=5; modes=(tracked base bound density);;
 esac
 for m in "${modes[@]}"; do
  GOMAXPROCS=1 taskset -c "$cpu" "tmp/re-$m.test" -test.run '^$' -test.bench '^BenchmarkLR33$/^(N17|N511|N512|N1024|N8192|N65536)$/^F[0-9]+$/^(S0|S2|S3|S7)$/^K8$' -test.benchmem -test.benchtime 110ms >"raw/bench-$m-re$rep.txt"
 done
done
