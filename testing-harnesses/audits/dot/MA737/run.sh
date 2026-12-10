#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma737/tmp" MA737_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma737/source/{zeros3.go,ma737_test.go}
(cd ma737/source;go test -c -o ../screen.test)>ma737/raw/compile.log 2>&1
ma737/screen.test -test.v -test.run '^TestMA737FusedRoots$' -test.timeout=210s >ma737/raw/matrix.log 2>&1
