#!/bin/bash
set -euo pipefail
cp code/spool_test.go probe/
(cd probe && GOMAXPROCS=3 go test -c -o ../spool-control.test)
mkdir -p raw/spool-control
export GOMAXPROCS=1
for i in 1 2 3 4; do
 taskset -c 0 ./spool-control.test -test.run '^$' -test.bench '^BenchmarkLR32SpoolNativeControl$' -test.benchtime=65ms -test.benchmem >"raw/spool-control/$i.log"
done
