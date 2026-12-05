#!/bin/bash
set -euo pipefail
: "${LR29_FIXTURES:?fixture directory}"
export GOMAXPROCS=3
export LR28_FIXTURES="${LR28_FIXTURES:-$LR29_FIXTURES}"
go test -race -v -count=1 -timeout 8m -run '^TestLR29Native$' .
go test -v -count=3 -timeout 6m -run '^(TestLR29StorePrices|TestZstdReachIsAStoreFeature)$' .
go test -v -count=1 -timeout 6m -run '^TestLR28SignedArchives$/^\.zst$' .
go build -trimpath -o "${1:?standalone binary path}" zeros3.go
sha256sum zeros3.go
