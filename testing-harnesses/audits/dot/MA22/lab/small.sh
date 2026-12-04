#!/usr/bin/env bash
set -euo pipefail
go=$1
mkdir -p small
python3 variants.py base.go.txt small/zeros3.go peer-small
"$(dirname "$go")/gofmt" -w small/zeros3.go
cp ma22_test.go reference_test.go extra_test.go small/
(cd small; "$go" test -c -o ../small.test zeros3.go ma22_test.go reference_test.go extra_test.go)
./small.test -test.v -test.run '^TestMA22PeerReadParity$' >small.log
for i in 0 1 2 3 4; do
    for a in $(if ((i%2));then echo 'small xbase';else echo 'xbase small';fi);do
        ./"$a.test" -test.run '^$' -test.bench '^BenchmarkMA22PeerShaped' -test.benchmem -test.benchtime=110ms >"small-$a.$i.bench"
    done
done
python3 summarize.py small-xbase small-small >small.tsv
