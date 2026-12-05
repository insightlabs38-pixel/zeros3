#!/usr/bin/env bash
# Use a clean detached DF38 source with the selected patch composition.
set -euo pipefail
: "${LR28_FIXTURES:?use the verified fixtures from code/run.sh}"
export GOMAXPROCS=3
go test -race -v -count=1 -timeout 8m -run '^(TestLR28ExactZstd|TestLR28FrameReset|TestLR28FSE)$' .
go test -v -count=1 -timeout 6m -run '^TestLR28SignedArchives$/^\.zst$' .
go test -v -count=1 -timeout 4m -run '^TestZstdReachIsAStoreFeature$' .
go build -trimpath -o "${1:?standalone output path}" zeros3.go
sha256sum zeros3.go
