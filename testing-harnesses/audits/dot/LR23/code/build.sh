#!/usr/bin/env bash
# Run from a disposable LR23 copy. Args: original DF37 zeros3.go, MA33 audit folder.
set -euo pipefail
src=$(realpath "$1"); ma=$(realpath "$2")
export GOMAXPROCS=4
mkdir -p variants raw
for v in stock prefix frontier shift prefix+frontier inline trace; do
    w=variants/$v
    mkdir -p "$w"
    python3 code/variants.py "$src" "$v" "$w/zeros3.go"
    gofmt -w "$w/zeros3.go"
    cp "$ma/code/primitives_test.go" "$w/ma33_test.go"
    cp "$ma/code/native_test.go" "$w/ma33_native_test.go"
    case "$v" in
        trace)
            cp code/trace_test.go "$w/lr23_trace_test.go"
            (cd "$w"; go test -c -o trace.test zeros3.go ma33_test.go ma33_native_test.go lr23_trace_test.go)
            continue;;
    esac
    cp code/search_test.go "$w/lr23_search_test.go"
    cp code/holdout_test.go "$w/lr23_holdout_test.go"
    (cd "$w"; go test -c -o confirm.test zeros3.go ma33_test.go ma33_native_test.go lr23_search_test.go lr23_holdout_test.go)
done
