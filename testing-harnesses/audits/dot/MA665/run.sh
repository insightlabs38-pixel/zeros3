#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p ma665/tmp
export TMPDIR="$r/ma665/tmp" PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
df -T "$TMPDIR" >ma665/filesystem.txt
(cd ma664/source;MA665_REFERENCE=1 go test -v -run '^TestMA665RejectedFillsDoNotCreateEmptyEntries$' -count=2)>ma665/reference.log 2>&1
(cd ma665/source;go test -race -v -run '^(TestMA665RejectedFillsDoNotCreateEmptyEntries|TestMA663InvalidatePartialTailWithoutAllocating|TestMA664SimulatedFloorKeepsAndReleases|TestMA664PartialWriteAndStatFailureReceipts|TestMA660PinnedWriterForgetsAndCloses)$' -count=2)>ma665/candidate.log 2>&1
