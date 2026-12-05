#!/bin/bash
set -euo pipefail
for ((i=0;i<100;i++)); do
 if grep -qE '^PASS$|^FAIL' raw/signed.log 2>/dev/null; then break; fi
 sleep 2
done
grep -qE '^PASS$|^FAIL' raw/signed.log
mkdir -p raw/final
cp variants/stock/go.mod code/audit_test.go "variants/composed/"
(cd variants/composed; go test -c -o composed.test)
variants/composed/composed.test -test.run '^TestMA42Exact$' -test.v -test.timeout=5m >raw/final-proof.log
for i in 1 2 3; do
 order=(stock composed); if ((i==2));then order=(composed stock);fi
 for lane in "${order[@]}"; do
  "variants/$lane/$lane.test" -test.run '^$' -test.bench '^BenchmarkMA42$/^(tiny|delta|big|authentic)$/^(pack|resolve|replay)$' -test.benchmem -test.benchtime=3x -test.cpu=3 >"raw/final/composed.$i.$lane.log" 2>&1
 done
done
python3 code/summary.py raw final stock >raw/final-summary.csv
