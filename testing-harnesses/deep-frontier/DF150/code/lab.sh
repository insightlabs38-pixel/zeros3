#!/bin/sh
# Builds the lab binary from the engine, the lab and the few helpers of the root tests it uses. usage: lab.sh OUT_BINARY
root=$(CDPATH= cd -- "$(dirname -- "$0")/../../../.." && pwd); w=$(mktemp -d)
cp "$root/go.mod" "$root/zeros3.go" "$w"; cp "$root/testing-harnesses/deep-frontier/DF150/code/zeros3_df150lab_test.go.txt" "$w/zeros3_df150lab_test.go"
cp "$root/testing-harnesses/deep-frontier/DF150/code/labhelp_test.go.txt" "$w/labhelp_test.go"
(cd "$w" && go test -vet=off -c -o "$1" .); e=$?; rm -rf "$w"; exit $e
