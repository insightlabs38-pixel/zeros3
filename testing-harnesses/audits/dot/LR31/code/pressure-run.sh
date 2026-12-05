#!/bin/bash
set -euo pipefail
export GOMAXPROCS=2
(cd probe && go test -c -o ../pressure.test)
export GOMAXPROCS=1
mkdir -p raw/pressure
for i in 1 2 3 4 5; do
 ./pressure.test -test.run '^$' -test.bench '^BenchmarkLR31Pressure$' -test.benchtime=125ms -test.benchmem >"raw/pressure/$i.log"
done
python3 code/receipt.py raw/pressure >raw/pressure-summary.csv
