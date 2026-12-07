#!/usr/bin/env bash
set -euo pipefail
root=${1:?root with base/smaller and measure dirs}
fixtures=${2:?pinned HAR directory}
out=${3:?output directory}
export GOMAXPROCS=1 GOGC=72 GOMEMLIMIT=2000MiB
for round in 1 2 3 4;do
 if ((round%2));then order=(base smaller alias);else order=(alias smaller base);fi
 for v in "${order[@]}";do
  actual=$v;[ "$v" != alias ] || actual=base
  for f in har-128-uncompressed har-128-zstd;do
   printf 'MA508 round=%d label=%s case=%s\n' "$round" "$v" "$f" >> "$out/$v.bench.log"
   (cd "$root/$actual"; MA503_FIXTURE="$fixtures/$f.parquet" "$root/measure/$actual.test" -test.run '^$' -test.bench '^BenchmarkMA503ParquetProducer$' -test.benchtime=3x -test.v) >> "$out/$v.bench.log" 2>&1
  done
 done
done
