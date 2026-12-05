#!/usr/bin/env bash
set -euo pipefail
d=$1; cd "$d/ma61"
actual=$(find "$d/lr34/tmp" -maxdepth 1 -type d -name 'wide.*' -print -quit)
for i in {1..3};do
 if ((i%2));then modes='perf-stock perf-selected';c=2;else modes='perf-selected perf-stock';c=5;fi
 for f in text-wide ladder-wide group-true;do
  path="$d/lr37/tmp/native-fixtures";if [ "$f" = group-true ];then path="$actual";fi
  for m in $modes;do
   MA61_FIXTURES="$path" MA61_FAMILY="$f" GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.v -test.timeout 5m \
     -test.run '^TestMA61NativeSolverTiming$' >"raw/nperf-$f-$m-$i.txt"
  done
 done
done
