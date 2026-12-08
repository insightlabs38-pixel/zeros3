#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p ma663/tmp
export TMPDIR="$r/ma663/tmp" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
df -T "$TMPDIR" >ma663/filesystem.txt
(cd ma663/source;go test -race -v -run '^(TestMA663InvalidatePartialTailWithoutAllocating|TestDF23DiskCacheRestart)$' -count=2) >ma663/qualification.log 2>&1
