#!/usr/bin/env bash
set -euo pipefail
go=$1
mkdir -p progress
python3 variants.py base.go.txt progress/zeros3.go peer-progress
"$(dirname "$go")/gofmt" -w progress/zeros3.go
cp ma22_test.go reference_test.go extra_test.go progress/
(cd progress; "$go" test -c -o ../progress.test zeros3.go ma22_test.go reference_test.go extra_test.go)
./progress.test -test.v -test.run '^TestMA22PeerReadParity$' >progress.log
for i in 0 1 2 3 4; do
    for a in $(if ((i%2));then echo 'progress guard xbase';else echo 'xbase guard progress';fi);do
        ./"$a.test" -test.run '^$' -test.bench '^BenchmarkMA22PeerShaped' -test.benchmem -test.benchtime=125ms >"progress-$a.$i.bench"
    done
done
python3 summarize.py progress-xbase progress-progress >progress.tsv
python3 summarize.py progress-xbase progress-guard >progress-guard.tsv
