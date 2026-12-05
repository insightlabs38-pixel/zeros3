#!/usr/bin/env bash
set -euo pipefail
for i in 1 2 3 4;do
 if ((i%2));then
  cache='stock writer buffer encode-both reserve'; memo='stock memo-exe memo-meta memo-both'; scan='stock scan'; c=${CPU_1:-2}
 else
  cache='reserve encode-both buffer writer stock'; memo='memo-both memo-meta memo-exe stock'; scan='scan stock'; c=${CPU_2:-5}
 fi
 for lane in cache memo scan;do
   case "$lane" in
      cache) order=$cache; pattern='^BenchmarkMA63CacheWrite$';;
      memo) order=$memo; pattern='^BenchmarkMA63Memo$';;
      scan) order=$scan; pattern='^BenchmarkMA63Scan$';;
   esac
   for v in $order;do
     GOMAXPROCS=1 taskset -c "$c" "tmp/$v.test" -test.cpu 1 -test.run '^$' -test.bench "$pattern" -test.benchmem -test.benchtime=90ms >"raw/bench-$lane-$v-$i.txt"
   done
 done
done
