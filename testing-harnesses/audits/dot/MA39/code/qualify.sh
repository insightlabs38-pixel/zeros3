#!/usr/bin/env bash
# From a detached scratch checkout with selected patch(es) and test overlays.
set -euo pipefail
: "${MA39_FIXTURES:?set to the verified fixture directory}"
export GOMAXPROCS=3
go test -race -v -timeout 12m -count 1 -run '^(TestMA39.*|TestC11GzipProofCheckpoint|TestZstdReach.*)$' .
go build -trimpath -o "${1:?target for standalone executable}" zeros3.go
sha256sum zeros3.go
