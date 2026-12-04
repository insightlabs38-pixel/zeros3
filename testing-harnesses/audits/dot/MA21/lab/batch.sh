#!/usr/bin/env bash
set -euo pipefail
go=$1
for n in batch-base batch; do
    mkdir -p "$n"
    cp batch_test.go "$n/"
    (cd "$n"; "$go" test -c -o "../$n.test" zeros3.go batch_test.go)
    ./"$n.test" -test.v -test.run '^TestMA21Batch' > "$n.log"
done
for i in 0 1 2 3 4; do
    for a in $(if ((i%2==0));then echo 'batch-base batch';else echo 'batch batch-base';fi); do
        ./"$a.test" -test.run '^$' -test.bench '^BenchmarkMA21Batch' -test.benchtime=90ms -test.benchmem >"$a.$i.bench"
    done
done
