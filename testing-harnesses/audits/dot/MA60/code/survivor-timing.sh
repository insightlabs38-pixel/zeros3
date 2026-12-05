#!/usr/bin/env bash
set -euo pipefail
for i in {1..4};do
 if ((i%2));then modes='surv-stock prefix cut survivor'; c=2;else modes='survivor cut prefix surv-stock';c=5;fi
 for m in $modes;do
  GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.run '^$' -test.bench '^BenchmarkMA60Survivors$' -test.benchmem -test.benchtime=160ms >"raw/surv-$m-$i.txt"
 done
 if ((i%2));then keys='surv-stock holder';else keys='holder surv-stock';fi
 for m in $keys;do
  GOMAXPROCS=1 taskset -c "$c" "tmp/$m.test" -test.run '^$' -test.bench '^BenchmarkMA60HolderKey' -test.benchmem -test.benchtime=160ms >"raw/key-$m-$i.txt"
 done
done
