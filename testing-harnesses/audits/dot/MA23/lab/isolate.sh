#!/usr/bin/env bash
set -euo pipefail
g=$1
for v in dual:frame-dual classes:frame-classes fetch-pool:fetch-pool fetch-match:fetch-match; do
    a=$(cut -d: -f1 <<<"$v")
    mode=$(cut -d: -f2 <<<"$v")
    mkdir -p "$a"
    python3 variants.py base.go.txt "$a/zeros3.go" "$mode"
    "$(dirname "$g")/gofmt" -w "$a/zeros3.go"
    cp ma23_test.go reference_test.go "$a/"
    (cd "$a"; "$g" test -c -o "../$a.test" zeros3.go ma23_test.go reference_test.go)
    ./"$a.test" -test.run '^TestMA23(FrameAllocator|SignedFetch|SignedRelay)$' -test.v >"$a.log"
done
for i in 0 1 2 3 4; do
    for a in $(if ((i%2));then echo 'fetch-match fetch-pool classes dual base';else echo 'base dual classes fetch-pool fetch-match';fi);do
        case "$a" in
          dual|classes) group='Frames|Relay';;
          base) group='Frames|Relay|Fetch';;
          *) group=Fetch;;
        esac
        ./"$a.test" -test.run '^$' -test.bench "^BenchmarkMA23($group)" -test.benchmem -test.benchtime=105ms >"isolated-$a.$i.bench"
    done
done
for a in dual classes fetch-pool fetch-match; do python3 summarize.py isolated-base "isolated-$a" >"$a.tsv";done
