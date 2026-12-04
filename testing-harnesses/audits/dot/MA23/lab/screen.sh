#!/usr/bin/env bash
set -euo pipefail
g=$1
for a in base all;do
    (cd "$a"; "$g" test -c -o "../$a.test" zeros3.go ma23_test.go reference_test.go) >"build-$a.log" 2>&1
    ./"$a.test" -test.v -test.run '^TestMA23' >"$a.log"
done
for i in 0 1 2 3 4;do
    for a in $(if ((i%2));then echo 'all base';else echo 'base all';fi);do
        ./"$a.test" -test.run '^$' -test.bench '^BenchmarkMA23' -test.benchmem -test.benchtime=75ms >"$a.$i.bench"
    done
done
