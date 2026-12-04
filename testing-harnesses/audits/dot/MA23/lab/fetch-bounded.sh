#!/usr/bin/env bash
set -euo pipefail
go=$1
mkdir -p fetch-bounded
python3 variants.py base.go.txt fetch-bounded/zeros3.go fetch-bounded
"$(dirname "$go")/gofmt" -w fetch-bounded/zeros3.go
cp ma23_test.go reference_test.go fetch-bounded/
(cd fetch-bounded; "$go" test -c -o ../fetch-bounded.test zeros3.go ma23_test.go reference_test.go)
./fetch-bounded.test -test.run '^TestMA23(SignedFetch|SignedRelay)$' -test.v >fetch-bounded.log
for i in 0 1 2 3 4;do
  for a in $(if ((i%2));then echo 'fetch-bounded base';else echo 'base fetch-bounded';fi);do
    ./"$a.test" -test.run '^$' -test.bench '^BenchmarkMA23Fetch' -test.benchmem -test.benchtime=100ms >"bounded-$a.$i.bench"
  done
done
python3 summarize.py bounded-base bounded-fetch-bounded >fetch-bounded.tsv
