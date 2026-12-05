#!/bin/bash
set -euo pipefail
./code/run-sort.sh
for i in 1 2 3 4; do
 if [ $((i%2)) = 1 ]; then core=0; order='stock fit single contiguous sketch'; else core=1; order='sketch contiguous single fit stock'; fi
 for m in $order; do
  type='(slice|reader)'
  if [[ "$m" == contiguous ]]; then type='reader'; elif [[ "$m" == fit || "$m" == single ]]; then type='slice'; fi
  mkdir -p "raw/recheck/$m"
  GOMAXPROCS=1 taskset -c "$core" "./$m.test" -test.run '^$' -test.bench "^BenchmarkMA47Sketch$/^${type}$/^(small|lua.tar|nginx.tar)$" -test.benchmem -test.benchtime=140ms >"raw/recheck/$m/$i.log"
 done
done
for i in 1 2 3; do
 if [ $((i%2)) = 1 ]; then order='stock sketch'; else order='sketch stock'; fi
 for m in $order; do
  mkdir -p "raw/threep/$m"
  GOMAXPROCS=3 taskset -c 0-2 "./$m.test" -test.run '^$' -test.bench '^BenchmarkMA47Sketch$/^slice$/^(small|nginx.tar)$' -test.benchmem -test.benchtime=120ms >"raw/threep/$m/$i.log"
 done
done
