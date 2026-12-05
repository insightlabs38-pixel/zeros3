#!/bin/bash
set -euo pipefail
export GOMAXPROCS=2
for m in stock sample8 relative sample8fast; do
 (cd "native/$m" && go test -c -o "../../$m.test")
 ./"$m.test" -test.run '^TestLR31Native' -test.v >"raw/native-$m.log"
done
for m in sample8 relative sample8fast; do
 diff <(grep LR31NATIVE raw/native-stock.log) <(grep LR31NATIVE "raw/native-$m.log")
done
export GOMAXPROCS=1
for i in 1 2 3 4 5; do
 case "$i" in
 1|5) order='stock sample8 relative sample8fast';;
 2|4) order='sample8fast relative sample8 stock';;
 3) order='sample8 stock sample8fast relative';;
 esac
 for m in $order; do
  mkdir -p "raw/nativebench/$m"
  ./"$m.test" -test.run '^$' -test.bench '^BenchmarkLR31Native$' -test.benchtime=55ms -test.benchmem >"raw/nativebench/$m/$i.log"
 done
done
for m in stock sample8 relative sample8fast; do
 python3 code/receipt.py "raw/nativebench/$m" >"raw/nativebench-$m.csv"
done
