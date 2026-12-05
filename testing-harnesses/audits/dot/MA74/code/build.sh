#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."
for v in "$@"; do
 k="tmp/$v"; mkdir -p "$k/testdata" patches
 python3 code/candidates.py base/zeros3.go "$k/zeros3.go" "${v//-/,}"
 gofmt -w "$k/zeros3.go"
 cp code/ma74*test.go "$k/"
 python3 code/rewrite_conformance.py "$MA74_QCORE/conformance_test.go" "$k/ma74_conformance_test.go"
 cp "$MA74_QCORE"/testdata/golden*.txt "$k/testdata/"
 if [[ "$v" = *iq4* ]]; then f='ncQcore_iq4Index(v)'; else f='ncQcore_bestIndexInt8(&ncQcore_kvaluesIQ4NL,v)'; fi
 printf 'package main\nfunc m74Lookup(v float32) int {return %s}\n' "$f" >"$k/ma74_lookup_test.go"
 if [[ "$v" != stock ]]; then diff -u --label a/zeros3.go --label b/zeros3.go base/zeros3.go "$k/zeros3.go" >"patches/$v.patch" || [ "$?" = 1 ]; fi
 (cd "$k"; go test -c -o kernel.test zeros3.go *test.go)
done
