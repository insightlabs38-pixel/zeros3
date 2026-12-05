#!/usr/bin/env bash
set -euo pipefail
fixtures=$1
for i in 1 2 3;do
 if ((i%2));then order='stock cache-core';c=${CPU_1:-2};else order='cache-core stock';c=${CPU_2:-5};fi
 for f in df32 text-wide ladder-wide;do
  for m in $order;do
   MA63_FIXTURES="$fixtures" MA63_FAMILY="$f" GOMAXPROCS=1 taskset -c "$c" "tmp/native-$m.test" -test.v -test.timeout 7m -test.run '^TestMA63NativeCacheTiming$' >"raw/timing-$f-$m-$i.txt"
  done
 done
done
