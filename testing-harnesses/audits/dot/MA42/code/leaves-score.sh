#!/bin/bash
set -euo pipefail
mkdir -p raw/{leaves,leaf-exact}
for ((i=0;i<180;i++)); do
 if grep -qx PASS raw/screen/replay.3.replay.log 2>/dev/null; then break; fi
 sleep 2
done
grep -qx PASS raw/screen/replay.3.replay.log
for v in leaf-full leaf-delta leaf-all; do
 mkdir -p "variants/$v"
 cp variants/stock/go.mod code/{audit_test,extra_test}.go "variants/$v/"
 python3 code/leaves.py variants/ingest/zeros3.go "$v" "variants/$v/zeros3.go"
 gofmt -w "variants/$v/zeros3.go"
 (cd "variants/$v"; go test -c -o "$v.test")
 "variants/$v/$v.test" -test.run '^(TestMA42Exact|TestMA42MultiPiece)$' -test.v -test.timeout=5m >"raw/leaf-exact/$v.log" 2>&1
 for i in 1 2 3; do
  order=(ingest "$v"); if ((i==2)); then order=("$v" ingest); fi
  for lane in "${order[@]}"; do
   "variants/$lane/$lane.test" -test.run '^$' -test.bench '^BenchmarkMA42$/^(tiny|delta|big|authentic)$/^resolve$' -test.benchmem -test.benchtime=3x -test.cpu=3 >"raw/leaves/$v.$i.$lane.log" 2>&1
  done
 done
done
