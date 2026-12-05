#!/bin/bash
set -euo pipefail
repo=${1:?local repo}
pin=a87a40f288f58495b4ec8049522ff31cd2fb4d43
mkdir -p cpu-full
git -C "$repo" archive "$pin" go.mod $(git -C "$repo" ls-tree --name-only "$pin"|grep '_test.go$') | tar -xf - -C cpu-full
cp code/{planner_test.go,native_test.go} cpu-full/
for m in stock compressor selected; do
 if [ "$m" = selected ];then a=work;else a=stock;fi
 cp "code/$a-adapter.txt" cpu-full/ma49adapter_test.go
 cp "variants/$m/zeros3.go" cpu-full/
 (cd cpu-full;go test -c -o "../tmp/cpu-$m.test")
done
for rep in 1 2 3; do
 case "$rep" in 1) cpu=2;modes=(stock selected compressor);;2)cpu=5;modes=(compressor stock selected);;3)cpu=2;modes=(selected compressor stock);;esac
 for m in "${modes[@]}";do
  GOMAXPROCS=1 taskset -c "$cpu" "tmp/cpu-$m.test" -test.run '^$' -test.bench '^BenchmarkMA49NativePlans$/^Targets12$' -test.benchmem -test.benchtime 4x >"raw/cpurecheck-$m-$rep.txt"
 done
done
python3 code/cpu-summary.py >raw/cpu-summary.tsv
