#!/usr/bin/env bash
set -euo pipefail
go=$1
for spec in dense-base:none dense-filter:root-filter dense-compact:root-filter,root-compact; do
    a=$(cut -d: -f1 <<<"$spec")
    mode=$(cut -d: -f2 <<<"$spec")
    mkdir -p "$a"
    python3 variants.py base.go.txt "$a/zeros3.go" "$mode"
    "$(dirname "$go")/gofmt" -w "$a/zeros3.go"
    cp ma22_test.go reference_test.go dense_test.go "$a/"
    (cd "$a"; "$go" test -c -o "../$a.test" zeros3.go ma22_test.go reference_test.go dense_test.go) >"build-$a.log" 2>&1
    ./"$a.test" -test.v -test.run '^TestMA22DenseParity$' >"$a.log"
done
for i in 0 1 2 3 4; do
    for a in $(if ((i%2));then echo 'dense-compact dense-filter dense-base';else echo 'dense-base dense-filter dense-compact';fi);do
        ./"$a.test" -test.run '^$' -test.bench '^BenchmarkMA22Dense' -test.benchtime=85ms -test.benchmem >"$a.$i.bench"
    done
done
for a in dense-filter dense-compact; do python3 summarize.py dense-base "$a" >"$a.tsv";done
