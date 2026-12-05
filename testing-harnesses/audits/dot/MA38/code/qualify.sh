#!/usr/bin/env bash
set -euo pipefail
# Run after the matched benchmark, from the verified combined scratch source.
export GOMAXPROCS=3
go test -race -v -count=1 -timeout 10m -run '^(TestMA38.*|TestMA8ServedAgainstCanonical|TestFB09.*|TestLR27TinyObjects)$' .
go build -trimpath -o "${1:?path for standalone result}" zeros3.go
sha256sum zeros3.go
