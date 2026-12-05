#!/bin/bash
set -euo pipefail
python3 code/variants.py base/zeros3.go near stock mru-local near-mru
for m in stock mru-local near-mru; do
 cp code/{near,replay}_test.go base/go.mod "near/$m/"
 gofmt -w "near/$m/zeros3.go"
 (cd "near/$m" && GOMAXPROCS=3 go test -c -o "../../$m-near.test")
 ./"$m-near.test" -test.run '^TestMA45CacheOrder$' -test.v >"raw/$m-near-exact.log"
 if [ "$m" != stock ]; then diff <(grep MA45LRU raw/stock-near-exact.log) <(grep MA45LRU "raw/$m-near-exact.log"); fi
done
export GOMAXPROCS=1
for i in 1 2 3; do
 if [ $((i%2)) = 1 ]; then order='stock mru-local near-mru'; else order='near-mru mru-local stock'; fi
 for m in $order; do
  mkdir -p "raw/near/$m"
  taskset -c 0 "./$m-near.test" -test.run '^$' -test.bench '^BenchmarkMA45ProgramCacheTrace$' -test.benchtime=85ms -test.benchmem >"raw/near/$m/$i.log"
 done
done
