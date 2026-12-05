#!/bin/bash
set -euo pipefail
python3 code/native_table.py probe/stock.go.txt native-table
for m in stock defer reserve both; do
 path="native-table/$m"
 cp probe/go.mod code/{live_index,native_growth}_test.go "$path/"
 gofmt -w "$path/"*.go
 (cd "$path" && GOMAXPROCS=3 go test -c -o "../../$m-native.test")
 gate=0; if [[ "$m" == defer || "$m" == both ]]; then gate=1; fi
 LR32_MISS_ONLY=$gate "./$m-native.test" -test.run '^TestLR32(Exact|NativeTable)' -test.v >"raw/native-$m-exact.log"
 if [[ "$m" != stock ]]; then
  diff <(sed -n 's/.*\(LR32WIRE shape=.* unique=[0-9]*\) payload=[0-9]*\( sha=.*\)/\1\2/p' raw/native-stock-exact.log) \
       <(sed -n 's/.*\(LR32WIRE shape=.* unique=[0-9]*\) payload=[0-9]*\( sha=.*\)/\1\2/p' "raw/native-$m-exact.log")
 fi
done
export GOMAXPROCS=1
for i in 1 2 3 4; do
 if [ $((i%2)) = 1 ]; then order='stock defer reserve both'; else order='both reserve defer stock'; fi
 for m in $order; do
  mkdir -p "raw/native/$m"
  taskset -c 0 "./$m-native.test" -test.run '^$' -test.bench '^BenchmarkLR32NativeGrowth$' -test.benchtime=80ms -test.benchmem >"raw/native/$m/$i.log"
 done
done
