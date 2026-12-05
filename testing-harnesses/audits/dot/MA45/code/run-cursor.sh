#!/bin/bash
set -euo pipefail
python3 code/variants.py base/zeros3.go extras stock cursor digest
for m in stock cursor; do
 cp code/cursor_test.go base/go.mod "extras/$m/"
 gofmt -w "extras/$m/zeros3.go"
 (cd "extras/$m" && GOMAXPROCS=3 go test -c -o "../../$m-cursor.test")
 ./"$m-cursor.test" -test.run '^TestMA45WindowCursor$' -test.v >"raw/$m-cursor-exact.log"
done
diff <(grep MA45CURSOR raw/stock-cursor-exact.log) <(grep MA45CURSOR raw/cursor-cursor-exact.log)
export GOMAXPROCS=1
for i in 1 2 3 4 5; do
 if [ $((i%2)) = 1 ]; then order='stock cursor'; else order='cursor stock'; fi
 for m in $order; do
  mkdir -p "raw/cursor/$m"
  taskset -c 0 "./$m-cursor.test" -test.run '^$' -test.bench '^BenchmarkMA45WindowCursor$' -test.benchtime=90ms -test.benchmem >"raw/cursor/$m/$i.log"
 done
done
