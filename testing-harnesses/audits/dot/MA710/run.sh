#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
mkdir -p ma710/{raw,tmp}
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma710/tmp"
# ma708/source: exact DF61-derived MA708 diagnostic source, plus MA705 and MA708 tests.
test "$(sha256sum ma708/source/zeros3.go|cut -d' ' -f1)" = 6419821916674bbf9a49ee737fd2b4555504666e64397b2c7a8d5348c915e124
sha256sum ma708/source/zeros3.go ma708/source/{ma705_test,ma708_test}.go >ma710/raw/source.txt
TIMEFORMAT='wall_s=%R'
{ time (cd ma708/source;go test -race -c -o ../../ma710/race.test); } >ma710/raw/compile.log 2>&1
{ time MA705_PATCH=1 ma710/race.test -test.v -test.run '^(TestMA708SharedRelease|TestMA708ReleaseDoesNotLeakToLaterRequests|TestMA705SignedReserveRetry)$' -test.count=3 -test.timeout=30s; } >ma710/raw/test.log 2>&1
