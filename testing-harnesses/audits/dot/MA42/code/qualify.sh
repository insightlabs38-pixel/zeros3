#!/bin/bash
set -euo pipefail
repo=${1:?repo}; pin=${2:-a87a40f288f58495b4ec8049522ff31cd2fb4d43}
mkdir -p full variants/composed
python3 code/variants.py variants/leaf-all/zeros3.go replay variants/composed/zeros3.go
if grep -qx PASS raw/header/exact.log 2>/dev/null; then
 python3 code/header_window.py variants/composed/zeros3.go variants/composed/zeros3.go
fi
gofmt -w variants/composed/zeros3.go
git -C "$repo" archive "$pin" | tar -xf - -C full
cp variants/composed/zeros3.go full/
cp code/{audit_test,extra_test,retention_test}.go full/
(
 cd full
 go test -count=1 -v -timeout 8m -run '^(TestMA42Exact|TestMA42MultiPiece|TestMA42PoolRetention|TestRepGitLabWireAndReaderAt|TestRepGitProductionPackAndIdx|TestRepGitHostileFallback|TestRepGitRecipeBoundaries)$' .
 go test -race -count=1 -timeout 8m -run '^TestMA42(Exact|MultiPiece)$' .
 go build -trimpath -o ../tmp/ma42-standalone zeros3.go
 sha256sum zeros3.go
)>raw/qualify.log 2>&1
