#!/usr/bin/env bash
set -euo pipefail
go=$1
for tag in dir sum queue single; do
    mkdir -p "$tag"
    case "$tag" in
      dir) variant=remote-dir;;
      sum) variant=remote-sum;;
      queue) variant=pipe-q;;
      single) variant=pipe-one;;
    esac
    python3 variants.py base.go.txt "$tag/zeros3.go" "$variant"
    "$(dirname "$go")/gofmt" -w "$tag/zeros3.go"
    cp ma21_test.go reference_test.go shim_test.go "$tag/"
    (cd "$tag"; "$go" test -c -o "../$tag.test" zeros3.go ma21_test.go reference_test.go shim_test.go)
done
for i in 0 1 2 3 4; do
    for tag in $(if ((i%2==0));then echo 'dir sum queue single';else echo 'single queue sum dir';fi); do
        case "$tag" in
           dir|sum) lab=Status;;
           *) lab=Pipe;;
        esac
        ./"$tag.test" -test.run '^$' -test.bench "^BenchmarkMA21$lab" -test.benchtime=100ms -test.benchmem >"$tag.$i.bench"
    done
done
