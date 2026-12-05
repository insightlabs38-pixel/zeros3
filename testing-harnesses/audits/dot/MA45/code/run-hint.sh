#!/bin/bash
set -euo pipefail
python3 code/variants.py base/zeros3.go hint residual-hint
python3 code/adapt-hint-test.py code/replay_test.go hint/residual-hint/replay_test.go
cp base/go.mod hint/residual-hint/
gofmt -w hint/residual-hint/*.go
(cd hint/residual-hint && GOMAXPROCS=3 go test -c -o ../../hint.test)
./hint.test -test.run '^TestMA45ExecExact$' -test.v >raw/hint-exact.log
diff <(grep MA45REPLAY raw/stock-exact.log) <(grep MA45REPLAY raw/hint-exact.log)
export GOMAXPROCS=1
for i in 1 2 3; do
 if [ $((i%2)) = 1 ]; then order='stock hint'; else order='hint stock'; fi
 for m in $order; do
  mkdir -p "raw/hint/$m"
  taskset -c 0 "./$m.test" -test.run '^$' -test.bench '^BenchmarkMA45Exec$' -test.benchmem -test.benchtime=90ms >"raw/hint/$m/$i.log"
 done
done
