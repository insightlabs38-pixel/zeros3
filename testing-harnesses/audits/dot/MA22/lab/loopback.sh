#!/usr/bin/env bash
set -euo pipefail
go=$1
mkdir -p end-to-end
cp selected/zeros3.go ma22_test.go reference_test.go extra_test.go end-to-end/
(cd end-to-end; "$go" test -c -o ../end-to-end.test zeros3.go ma22_test.go reference_test.go extra_test.go)
for i in 0 1 2 3 4; do
    for a in $(if ((i%2));then echo 'end-to-end xbase';else echo 'xbase end-to-end';fi);do
        ./"$a.test" -test.run '^$' -test.bench '^BenchmarkMA22WorkerLoopback' -test.benchmem -test.benchtime=180ms >"end-$a.$i.bench"
    done
done
python3 summarize.py end-xbase end-end-to-end >end-to-end.tsv
