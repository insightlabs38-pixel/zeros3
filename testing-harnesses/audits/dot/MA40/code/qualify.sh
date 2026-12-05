#!/bin/bash
# Run from detached DF38 with the chosen candidate and test files applied.
set -euo pipefail
: "${LR28_FIXTURES:?verified fixtures}"
export GOMAXPROCS=3 MA40_HOLDOUT=1
go test -race -v -count=1 -timeout=8m -run '^(TestLR28ExactZstd|TestMA40Inverse|TestMA40Holdout|TestMA40MultiFrameExact|TestMA40AnchoredReplay|TestMA40ConcurrentExact)$' .
go test -v -count=1 -timeout=6m -run '^TestLR28SignedArchives$/^\.zst$' .
go test -v -count=1 -timeout=4m -run '^TestZstdReachIsAStoreFeature$' .
go build -trimpath -o "${1:?standalone binary path}" zeros3.go
sha256sum zeros3.go
