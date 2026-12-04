#!/usr/bin/env bash
set -euo pipefail
g=$1
mkdir -p budget-base budget-skip
cp base.go.txt budget-base/zeros3.go
python3 variants.py base.go.txt budget-skip/zeros3.go skip-copy
"$(dirname "$g")/gofmt" -w budget-skip/zeros3.go
for a in budget-base budget-skip; do
    cp budget_test.go "$a/"
    (cd "$a"; "$g" test -c -o "../$a.test" zeros3.go budget_test.go)
done
for i in 0 1 2 3 4; do
    for a in $(if ((i%2==0));then echo 'budget-base budget-skip';else echo 'budget-skip budget-base';fi); do
        ./"$a.test" -test.run '^$' -test.bench '^BenchmarkMA21Budget' -test.benchtime=70ms -test.benchmem >"$a.$i.bench"
    done
done
python3 summarize.py budget-base budget-skip >budget.tsv
