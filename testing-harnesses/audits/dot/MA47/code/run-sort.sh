#!/bin/bash
set -euo pipefail
python3 code/variants.py base/zeros3.go sorter stock sort
for m in stock sort; do
 cp base/go.mod code/sort_test.go "sorter/$m/"
 shim=stock; if [ "$m" = sort ]; then shim=direct; fi
 cp "code/sort-$shim.txt" "sorter/$m/adapter_test.go"
 gofmt -w "sorter/$m/"*.go
 (cd "sorter/$m" && GOMAXPROCS=3 go test -c -o "../../$m-sort.test")
 "./$m-sort.test" -test.run '^TestMA47OrderExact$' -test.v >"raw/$m-sort-exact.log"
done
diff <(grep -o 'MA47ORDER .*' raw/stock-sort-exact.log) <(grep -o 'MA47ORDER .*' raw/sort-sort-exact.log)
export GOMAXPROCS=1
for i in 1 2 3 4; do
 if [ $((i%2)) = 1 ]; then order='stock sort'; else order='sort stock'; fi
 for m in $order; do
  mkdir -p "raw/sort/$m"
  taskset -c 0 "./$m-sort.test" -test.run '^$' -test.bench '^BenchmarkMA47Order$' -test.benchtime=90ms -test.benchmem >"raw/sort/$m/$i.log"
 done
done
mkdir -p raw/sort-ablation
for i in 1 2 3; do
 taskset -c 0 ./stock-sort.test -test.run '^$' -test.bench '^BenchmarkMA47OrderAblations$' -test.benchtime=80ms -test.benchmem >"raw/sort-ablation/$i.log"
done
