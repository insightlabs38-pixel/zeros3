#!/bin/bash
set -euo pipefail
mkdir -p tmp/layout
python3 code/layout-extract.py base/zeros3.go tmp/layout/model.go
cp code/layout_pilot_test.go tmp/layout/
(cd tmp/layout;go test -c -o ../layout-pilot.test model.go layout_pilot_test.go)
tmp/layout-pilot.test -test.v -test.run '^TestMA57LayoutScreen$' >raw/layout-exact.txt
for i in {1..5};do
 if ((i%2==0));then c=5;ms=(rebuild sparse stock);else c=2;ms=(stock sparse rebuild);fi
 for m in "${ms[@]}";do
  MA57_LAYOUT="$m" GOMAXPROCS=1 taskset -c "$c" tmp/layout-pilot.test -test.run '^$' -test.bench '^BenchmarkMA57Layout$' -test.benchtime 150ms -test.benchmem >"raw/layout-$m-$i.txt"
 done
done
python3 code/pairs.py layout >raw/layout-pairs.tsv
