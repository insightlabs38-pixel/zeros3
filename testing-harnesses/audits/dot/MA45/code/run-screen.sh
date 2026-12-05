#!/bin/bash
set -euo pipefail
mkdir -p variants raw
python3 code/variants.py base/zeros3.go variants
for m in stock first residual ordered mru-global mru-local; do
 cp base/go.mod code/replay_test.go "variants/$m/"
 gofmt -w "variants/$m/zeros3.go"
 (cd "variants/$m" && GOMAXPROCS=3 go test -c -o "../../$m.test")
 ./"$m.test" -test.run '^TestMA45' -test.v >"raw/$m-exact.log"
 if [ "$m" != stock ]; then
   diff <(grep -E 'MA45(REPLAY|LRU) ' raw/stock-exact.log) <(grep -E 'MA45(REPLAY|LRU) ' "raw/$m-exact.log") >"raw/$m-vs-stock.diff"
 fi
done
export GOMAXPROCS=1
for i in 1 2 3; do
 case "$i" in
 1) order='stock first residual ordered mru-global mru-local';;
 2) order='mru-local mru-global ordered residual first stock';;
 3) order='residual stock first mru-local mru-global ordered';;
 esac
 for m in $order; do
  pat='^BenchmarkMA45(Exec|Cache)$'
  if [[ "$m" == mru-* ]]; then pat='^BenchmarkMA45Cache$'; elif [[ "$m" != stock ]]; then pat='^BenchmarkMA45Exec$'; fi
  mkdir -p "raw/screen/$m"
  taskset -c 0 "./$m.test" -test.run '^$' -test.bench "$pat" -test.benchtime=90ms -test.benchmem >"raw/screen/$m/$i.log"
 done
done
