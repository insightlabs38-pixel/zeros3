#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p ma664/tmp
export TMPDIR="$r/ma664/tmp" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
df -T "$TMPDIR" >ma664/filesystem.txt
(cd ma664/source;go test -race -v -run '^(TestMA664SimulatedFloorKeepsAndReleases|TestMA664PartialWriteAndStatFailureReceipts|TestMA663InvalidatePartialTailWithoutAllocating)$' -count=2) >ma664/qualification.log 2>&1
