#!/bin/bash
set -euo pipefail
python3 code/variants.py base/zeros3.go variants
for m in stock exact binary combined lazy; do
 cp base/go.mod code/reach_test.go "variants/$m/"
 shim=stock
 [[ "$m" != binary && "$m" != combined ]] || shim=binary
 cp "code/${shim}_adapter.txt" "variants/$m/adapter_test.go"
 gofmt -w "variants/$m/"*.go
 (cd "variants/$m" && GOMAXPROCS=3 go test -c -o "../../$m.test")
 ./"$m.test" -test.run '^TestMA46Reach' -test.v >"raw/$m-exact.log"
 if [[ "$m" != stock ]]; then diff <(grep -o 'MA46REACH .*' raw/stock-exact.log) <(grep -o 'MA46REACH .*' "raw/$m-exact.log"); fi
done
export GOMAXPROCS=1
for i in 1 2 3; do
 case "$i" in
 1) order='stock exact binary combined lazy';;
 2) order='lazy combined binary exact stock';;
 3) order='binary stock lazy exact combined';;
 esac
 for m in $order; do
  mkdir -p "raw/screen/$m"
  taskset -c 0 "./$m.test" -test.run '^$' -test.bench '^BenchmarkMA46Reach$' -test.benchmem -test.benchtime=110ms >"raw/screen/$m/$i.log"
 done
done
