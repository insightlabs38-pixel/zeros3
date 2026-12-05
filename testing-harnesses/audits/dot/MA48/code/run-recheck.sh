#!/bin/bash
set -euo pipefail
for i in 1 2 3 4; do
 if [ $((i%2)) = 1 ]; then cpu=0; order='stock rank top clear group'; else cpu=1; order='group clear top rank stock'; fi
 for m in $order; do
  case "$m" in
   stock|rank|top)
     mkdir -p "raw/recheck-rank/$m"
     GOMAXPROCS=1 taskset -c "$cpu" "./$m.test" -test.run '^$' -test.bench '^BenchmarkMA48Candidates$/^(history|sparse)$/^(4096|65536)$' -test.benchtime=145ms -test.benchmem >"raw/recheck-rank/$m/$i.log";;
  esac
  case "$m" in
   stock|clear|group)
     mkdir -p "raw/recheck-group/$m"
     GOMAXPROCS=1 taskset -c "$cpu" "./$m.test" -test.run '^$' -test.bench '^BenchmarkMA48Group$/^(24|512)$/^(13|270)$' -test.benchtime=145ms -test.benchmem >"raw/recheck-group/$m/$i.log";;
  esac
 done
done
