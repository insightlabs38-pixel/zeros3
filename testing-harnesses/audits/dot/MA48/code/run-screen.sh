#!/bin/bash
set -euo pipefail
python3 code/variants.py base/zeros3.go variants
for m in stock top hint rank clear union group; do
 glue=stock
 if [[ "$m" == union || "$m" == group ]]; then glue=union; fi
 cp base/go.mod code/planner_test.go "variants/$m/"
 cp "code/${glue}_adapter.txt" "variants/$m/adapter_test.go"
 gofmt -w "variants/$m/"*.go
 (cd "variants/$m" && GOMAXPROCS=3 go test -c -o "../../$m.test")
 "./$m.test" -test.run '^TestMA48' -test.v >"raw/$m-exact.log"
 if [ "$m" != stock ]; then diff <(grep -o 'MA48\(ORDER\|GROUP\) .*' raw/stock-exact.log) <(grep -o 'MA48\(ORDER\|GROUP\) .*' "raw/$m-exact.log"); fi
done
export GOMAXPROCS=1
for i in 1 2 3; do
 if [ $((i%2)) = 1 ]; then order='stock top hint rank clear union group'; else order='group union clear rank hint top stock'; fi
 for m in $order; do
  case "$m" in
   stock) pat='^BenchmarkMA48(Candidates|Group)$';;
   top|hint|rank) pat='^BenchmarkMA48Candidates$';;
   *) pat='^BenchmarkMA48Group$';;
  esac
  mkdir -p "raw/screen/$m"
  taskset -c 0 "./$m.test" -test.run '^$' -test.bench "$pat" -test.benchmem -test.benchtime=80ms >"raw/screen/$m/$i.log"
 done
done
