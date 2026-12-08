#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d="$(dirname "$r")"
mkdir -p ma661/tmp
export TMPDIR="$r/ma661/tmp" MA657_CORPUS="$r/lr330/corpus" MA660_MODE=concurrent PATH="$d/toolchain/go/bin:$PATH" GOCACHE="$d/cache" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local
df -T "$TMPDIR" >ma661/filesystem.txt
(cd ma661/source;go test -race -c -o ../check-race.test)>ma661/compile.log 2>&1
(cd ma661/source;../check-race.test -test.v -test.run '^(TestMA660RealSignedCapacity|TestMA660PinnedWriterForgetsAndCloses|TestMA661CompatibilityAcrossReceipts)$' -test.count=1)>ma661/qualification.log 2>&1
