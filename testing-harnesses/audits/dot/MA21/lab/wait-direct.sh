#!/usr/bin/env bash
set -euo pipefail
g=$1
mkdir -p wait-direct
python3 variants.py base.go.txt wait-direct/zeros3.go small-wait-direct
"$(dirname "$g")/gofmt" -w wait-direct/zeros3.go
cp ma21_test.go reference_test.go shim_test.go wait-direct/
(cd wait-direct; "$g" test -c -o ../wait-direct.test zeros3.go ma21_test.go reference_test.go shim_test.go)
./wait-direct.test -test.run '^TestMA21FlightLifecycle$' -test.v >wait-direct.log
for i in 0 1 2 3 4; do
    for a in $(if ((i%2==0));then echo 'base wait-direct';else echo 'wait-direct base';fi);do
        ./"$a.test" -test.run '^$' -test.bench '^BenchmarkMA21Flight' -test.benchtime=200ms -test.benchmem >"wait-$a.$i.bench"
    done
done
python3 summarize.py wait-base wait-wait-direct >wait-direct.tsv
