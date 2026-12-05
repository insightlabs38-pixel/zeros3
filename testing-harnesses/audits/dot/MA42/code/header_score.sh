#!/bin/bash
set -euo pipefail
mkdir -p variants/ahead-header raw/header
python3 code/header_window.py variants/ahead/zeros3.go variants/ahead-header/zeros3.go
cp variants/ahead/{go.mod,audit_test.go} variants/ahead-header/
gofmt -w variants/ahead-header/zeros3.go
(cd variants/ahead-header; go test -c -o ahead-header.test)
variants/ahead-header/ahead-header.test -test.run '^TestMA42Exact$' -test.v -test.timeout=5m >raw/header/exact.log 2>&1
for i in 1 2 3; do
 order=(ahead ahead-header); if ((i==2));then order=(ahead-header ahead);fi
 for v in "${order[@]}"; do
  "variants/$v/$v.test" -test.run '^$' -test.bench '^BenchmarkMA42$/^(tiny|tiny256|big|authentic)$/^pack$' -test.benchmem -test.benchtime=3x -test.cpu=3 >"raw/header/$i.$v.log" 2>&1
 done
done
