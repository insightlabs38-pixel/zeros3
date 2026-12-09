#!/usr/bin/env bash
# Run from a recovered campaign scratch directory. df61 contains the tests
# from the exact closed commit, and evidence/MA700 contains the published generator.
set -euo pipefail
cd "$(dirname "$0")/.."; d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma707/tmp"
test "$(sha256sum df61/zeros3.go|cut -c1-8)" = 8068e977
mkdir -p ma707/{source,raw,tmp}
cp -l df61/go.mod df61/*_test.go ma707/source/
python3 evidence/MA700/prepare.py df61/zeros3.go ma707/source/zeros3.go
cp ma705/ma705_test.go ma707/source/
gofmt -w ma707/source/zeros3.go
TIMEFORMAT='wall_s=%R user_s=%U sys_s=%S'
printf 'start %s\n' "$(date -u -Iseconds)" >ma707/raw/compile.log
{ time (cd ma707/source;go test -c -o ../screen.test); } >>ma707/raw/compile.log 2>&1
printf 'compile_exit=0 finish=%s\n' "$(date -u -Iseconds)" >>ma707/raw/compile.log
{ time MA705_PATCH=1 ma707/screen.test -test.v -test.run '^(TestMA705SignedReserveRetry|TestDF55SpaceBallastLifecycle)$' -test.count=2 -test.timeout=30s; } >ma707/raw/test.log 2>&1
sha256sum df61/zeros3.go ma707/source/zeros3.go ma707/screen.test >ma707/raw/sha256.txt
