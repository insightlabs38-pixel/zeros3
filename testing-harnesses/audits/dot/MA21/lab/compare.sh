#!/usr/bin/env bash
set -euo pipefail
for i in 0 1 2 3 4; do
    for a in $(if ((i%2==0));then printf 'base selected';else printf 'selected base';fi); do
        ./"$a.test" -test.run '^$' \
          -test.bench '^BenchmarkMA21(Range|Status|Uploads|Door|Offer|StreamPlan|Flight|Pipe)' \
          -test.benchtime=140ms -test.benchmem >"confirm-$a.$i.bench"
    done
done
python3 summarize.py confirm-base confirm-selected >selected.tsv
