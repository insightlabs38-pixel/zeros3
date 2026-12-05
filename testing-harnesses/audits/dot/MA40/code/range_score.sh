#!/bin/bash
set -euo pipefail
tmp="$PWD/range-qualification"
mkdir -p "$tmp"/{stock,range} raw/range
for v in stock range;do
 cp "variants/$v/zeros3.go" variants/stock/go.mod variants/stock/lr28_parse_test.go code/{ownership_test.go,range_test.go} "$tmp/$v"
 (cd "$tmp/$v"; go test -c -o "$v.test")
 "$tmp/$v/$v.test" -test.run '^TestMA40AnchoredReplay$' -test.v >"raw/range/$v.exact.log"
done
for i in 1 2 3 4 5;do
 order=(stock range);if ((i%2==0)); then order=(range stock);fi
 for v in "${order[@]}";do
  "$tmp/$v/$v.test" -test.run '^$' -test.bench '^BenchmarkMA40Range$' -test.benchtime=3x -test.benchmem -test.cpu=3 >"raw/range/$i.$v.log"
 done
done
