#!/bin/bash
set -euo pipefail
mkdir -p raw/prefix
for v in requested ring sparse;do
 mkdir -p "prefix-variants/$v"
 cp "variants/$v/zeros3.go" variants/stock/go.mod code/{native_test.go,prefix_test.go} "prefix-variants/$v/"
 (cd "prefix-variants/$v"; go test -c -o "$v.test")
done
for i in 1 2 3;do
 order=(requested ring sparse)
 if ((i==2)); then order=(sparse requested ring); fi
 if ((i==3)); then order=(ring sparse requested); fi
 for v in "${order[@]}";do
  "prefix-variants/$v/$v.test" -test.run '^$' -test.bench '^BenchmarkLR29FirstBlocks$' -test.benchtime=3x -test.benchmem -test.count=1 -test.cpu=3 >"raw/prefix/$i.$v.log"
 done
done
