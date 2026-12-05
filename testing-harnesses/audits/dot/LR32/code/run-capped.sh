#!/bin/bash
set -euo pipefail
python3 code/native_table.py probe/stock.go.txt capped-control capped
cp probe/go.mod code/{native_growth,live_index}_test.go capped-control/capped/
gofmt -w capped-control/capped/*.go
(cd capped-control/capped && GOMAXPROCS=3 go test -c -o ../../capped.test)
LR32_MISS_ONLY=1 ./capped.test -test.run '^TestLR32(Exact|NativeRetained|NativeTable)' -test.v >raw/native-capped-exact.log
diff <(sed -n 's/.*\(LR32WIRE shape=.* unique=[0-9]*\) payload=[0-9]*\( sha=.*\)/\1\2/p' raw/native-stock-exact.log) \
     <(sed -n 's/.*\(LR32WIRE shape=.* unique=[0-9]*\) payload=[0-9]*\( sha=.*\)/\1\2/p' raw/native-capped-exact.log)
export GOMAXPROCS=1
for i in 1 2 3 4; do
 if [ $((i%2)) = 1 ]; then order='stock both capped'; else order='capped both stock'; fi
 for m in $order; do
  mkdir -p "raw/capped/$m"
  bin=./$m-native.test; if [ "$m" = capped ]; then bin=./capped.test; fi
  taskset -c 0 "$bin" -test.run '^$' -test.bench '^BenchmarkLR32NativeGrowth/(all-unique|partial-after-grow)$/^(65536|98304)$' -test.benchtime=130ms -test.benchmem >"raw/capped/$m/$i.log"
 done
done
# Same-stream comparison for the bounded scratch test, sequentially scored.
./code/run-spool-control.sh
