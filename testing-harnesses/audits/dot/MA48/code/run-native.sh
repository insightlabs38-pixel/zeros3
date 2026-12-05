#!/bin/bash
set -euo pipefail
repo=${1:?repo}
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p full raw; git -C "$repo" archive "$pin" | tar -xf - -C full
cp code/native_plan_test.go full/
python3 code/variants.py base/zeros3.go economics stock guard reuse economics
for m in stock guard reuse economics; do
 cp "economics/$m/zeros3.go" full/
 gofmt -w full/zeros3.go
 (cd full && GOMAXPROCS=3 go test -c -o "../native-$m.test")
 "./native-$m.test" -test.run '^TestMA48NativePlannerCosts$' -test.timeout 6m -test.v >"raw/native-$m-exact.log"
 if [ "$m" != stock ]; then diff <(grep -o 'MA48NATIVE .*' raw/native-stock-exact.log) <(grep -o 'MA48NATIVE .*' "raw/native-$m-exact.log"); fi
done
export GOMAXPROCS=1
for i in 1 2 3; do
 if [ $((i%2)) = 1 ]; then order='stock guard reuse economics'; else order='economics reuse guard stock'; fi
 for m in $order; do
  mkdir -p "raw/native/$m"
  taskset -c 0 "./native-$m.test" -test.run '^$' -test.bench '^BenchmarkMA48NativePlanner$' -test.benchmem -test.benchtime=60ms >"raw/native/$m/$i.log"
 done
done
