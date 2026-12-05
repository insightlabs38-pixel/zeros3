#!/usr/bin/env bash
set -euo pipefail
work=$1;dense=$2;passes=$3
export TMPDIR="$work" GOMAXPROCS=3
for ((i=1;i<=passes;i++));do
 if ((i%2));then caps='65536 1024';cpus=2,4,5;else caps='1024 65536';cpus=2,3,5;fi
 for f in dense-9 hetero-9;do
  for k in $caps;do
   LR38_FIXTURES="$dense" LR38_FAMILY="$f" LR38_BLOCK_KIB=$k python3 code/rss.py "raw/schedule-$f-$k-$i.rss" taskset -c "$cpus" \
     "$work/block.test" -test.v -test.run '^TestLR38WarmBlock$' >"raw/schedule-$f-$k-$i.txt"
  done
 done
done
