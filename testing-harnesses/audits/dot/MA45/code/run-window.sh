#!/bin/bash
set -euo pipefail
repo=${1:?repository}
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p full raw
git -C "$repo" archive "$pin" | tar -xf - -C full
cp code/window_test.go full/
python3 code/variants.py base/zeros3.go extras stock cursor digest
for m in stock digest; do
 cp "extras/$m/zeros3.go" full/
 gofmt -w full/zeros3.go
 (cd full && GOMAXPROCS=3 go test -c -o "../window-$m.test")
 whole=0
 [ "$m" != digest ] || whole=1
 MA45_WHOLE_HASH_ONLY=$whole ./"window-$m.test" -test.run '^TestMA45NativeWindowSigned$' -test.timeout 4m -test.v >"raw/$m-window.log"
done
export GOMAXPROCS=1
for i in 1 2 3; do
 if [ $((i%2)) = 1 ]; then order='stock digest'; else order='digest stock'; fi
 for m in $order; do
  mkdir -p "raw/digest/$m"
  taskset -c 0 "./window-$m.test" -test.run '^$' -test.bench '^BenchmarkMA45DigestOpen$' -test.benchmem -test.benchtime=90ms >"raw/digest/$m/$i.log"
 done
done
