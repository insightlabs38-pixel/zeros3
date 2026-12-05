#!/bin/bash
set -euo pipefail
python3 code/variants.py base/zeros3.go extended stock lazy sorted binary-sorted small-state ancestry binary-state
for m in stock lazy sorted binary-sorted small-state ancestry binary-state; do
 dest="extended/$m"
 cp base/go.mod code/empty_reach_test.go "$dest/"
 case "$m" in
 sorted|binary-sorted) python3 code/adapt-sorted-test.py code/reach_test.go "$dest/reach_test.go";;
 small-state|binary-state) python3 code/adapt-state-test.py code/reach_test.go "$dest/reach_test.go";;
 *) cp code/reach_test.go "$dest/";;
 esac
 shim=stock; if [[ "$m" == binary-* ]]; then shim=binary; fi
 cp "code/${shim}_adapter.txt" "$dest/adapter_test.go"
 gofmt -w "$dest/"*.go
 (cd "$dest" && GOMAXPROCS=3 go test -c -o "../../ext-$m.test")
 ./ext-"$m".test -test.run '^TestMA46' -test.v >"raw/ext-$m-exact.log"
 if [[ "$m" != stock ]]; then diff <(grep -o 'MA46REACH .*' raw/ext-stock-exact.log) <(grep -o 'MA46REACH .*' "raw/ext-$m-exact.log"); fi
done
export GOMAXPROCS=1
for i in 1 2 3; do
 if [ $((i%2)) = 1 ]; then order='stock lazy sorted binary-sorted small-state ancestry binary-state'; else order='binary-state ancestry small-state binary-sorted sorted lazy stock'; fi
 for m in $order; do
  mkdir -p "raw/extended/$m"
  taskset -c 0 "./ext-$m.test" -test.run '^$' -test.bench '^BenchmarkMA46(Reach|EmptyContext)$' -test.benchmem -test.benchtime=90ms >"raw/extended/$m/$i.log"
 done
done
