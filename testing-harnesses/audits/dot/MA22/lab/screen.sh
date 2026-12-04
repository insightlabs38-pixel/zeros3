#!/usr/bin/env bash
set -euo pipefail
go=$1
for tag in base all; do
  (cd "$tag"; "$go" test -c -o "../$tag.test" zeros3.go ma22_test.go reference_test.go) >"build-$tag.log" 2>&1
  ./"$tag.test" -test.v -test.run '^TestMA22' >"$tag.log"
done
for i in 0 1 2 3 4; do
    for tag in $(if ((i%2==0));then echo 'base all';else echo 'all base';fi);do
        ./"$tag.test" -test.run '^$' -test.bench '^BenchmarkMA22' -test.benchtime=75ms -test.benchmem >"$tag.$i.bench"
    done
done
