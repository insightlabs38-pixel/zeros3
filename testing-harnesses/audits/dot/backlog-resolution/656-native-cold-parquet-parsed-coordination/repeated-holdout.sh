#!/bin/bash
W="$1";P="$W/pqparsed656-candidate";D=/tmp/zs-pqparsed656-native;B=/tmp/zs-pqparsed656.test
export GOGC=90 ZEROS3_BACKLOG_656_WIDE="$W/pq245-study/fixtures"
cd "$D" || exit 1
for i in 4 2 1; do
 GOMAXPROCS=$i "$B" -test.run '^TestBacklogParquetParsedFlight656$' -test.v -test.timeout=15m > "$P/holdout-procs-$i.txt" 2>&1 || { echo "FAIL $i"; exit 1; }
done
echo PASS
