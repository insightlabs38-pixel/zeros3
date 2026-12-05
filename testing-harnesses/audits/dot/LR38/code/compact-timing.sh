#!/usr/bin/env bash
set -euo pipefail
work=$1
fixture=$2
actual=$3
passes=$4
export TMPDIR="$work"
for ((i=1;i<=passes;i++)); do
  if ((i%2)); then modes='plain interleaved split'; core=2; cpus=2,4,5
  else modes='split interleaved plain';core=5;cpus=2,3,5;fi
  for family in text-wide binary-wide ladder-wide group-true;do
    directory=$fixture
    if [ "$family" = group-true ];then directory=$actual;fi
    for m in $modes; do
      LR38_FIXTURES="$directory" LR38_FAMILY="$family" GOMAXPROCS=3 python3 code/rss.py "raw/native-$family-$m-$i.rss" taskset -c "$cpus" \
        "$work/$m.test" -test.v -test.run '^TestLR38WarmBlock$' >"raw/native-$family-$m-$i.txt"
    done
  done
done
for ((i=1;i<=passes+1;i++)); do
  if ((i%2)); then modes='interleaved split';core=2
  else modes='split interleaved';core=5;fi
  for m in $modes;do
    GOMAXPROCS=1 taskset -c "$core" "$work/$m.test" -test.run '^$' -test.bench '^BenchmarkLR38CompactIndex$' -test.benchmem \
      -test.benchtime=160ms >"raw/direct-$m-$i.txt"
  done
done
