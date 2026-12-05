#!/usr/bin/env bash
set -euo pipefail
work=$1; fixtures=$2; actual=$3; passes=$4
export TMPDIR="$work"
for ((i=1;i<=passes;i++));do
  if ((i%2));then modes='plain interleaved probe';cpus=2,4,5;core=2;else modes='probe interleaved plain';cpus=2,3,5;core=5;fi
  for f in text-wide binary-wide group-true;do
   path=$fixtures;if [ "$f" = group-true ];then path=$actual;fi
   for m in $modes;do
    LR38_FIXTURES="$path" LR38_FAMILY=$f GOMAXPROCS=3 python3 code/rss.py "raw/probe-$f-$m-$i.rss" taskset -c "$cpus" \
     "$work/$m.test" -test.v -test.run '^TestLR38WarmBlock$' >"raw/probe-$f-$m-$i.txt"
   done
  done
  for m in $modes;do
    [ "$m" != plain ] || continue
    GOMAXPROCS=1 taskset -c "$core" "$work/$m.test" -test.run '^$' -test.bench '^BenchmarkLR38CompactIndex$' -test.benchmem -test.benchtime=150ms >"raw/probe-direct-$m-$i.txt"
  done
done
