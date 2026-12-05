#!/bin/bash
set -euo pipefail
repo=${1:?repo}
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p full raw
git -C "$repo" archive "$pin" | tar -xf - -C full
cp code/native_reach_test.go full/
for m in stock combined binary-state binary-sorted; do
 case "$m" in stock|combined) src=variants;; *) src=extended;; esac
 cp "$src/$m/zeros3.go" full/
 printf 'package main\nvar ma46BenchSink int\n' >full/ma46_sink_test.go
 (cd full && GOMAXPROCS=3 go test -c -o "../native-$m.test")
 "./native-$m.test" -test.run '^TestMA46NativeReachability$' -test.timeout 4m -test.v >"raw/native-$m-exact.log"
 if [[ "$m" != stock ]]; then diff <(grep -o 'MA46NATIVE .*' raw/native-stock-exact.log) <(grep -o 'MA46NATIVE .*' "raw/native-$m-exact.log"); fi
done
export GOMAXPROCS=1
for i in 1 2 3 4; do
 if [ $((i%2)) = 1 ]; then order='stock combined binary-state binary-sorted'; else order='binary-sorted binary-state combined stock'; fi
 for m in $order; do
  mkdir -p "raw/native/$m"
  taskset -c 0 "./native-$m.test" -test.run '^$' -test.bench '^BenchmarkMA46NativeReach$' -test.benchmem -test.benchtime=90ms >"raw/native/$m/$i.log"
 done
done
