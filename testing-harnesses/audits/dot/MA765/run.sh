#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma765/tmp" MA765_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma765/source/{zeros3.go,ma765_test.go}
(cd ma765/source;go test -c -o ../screen.test)>ma765/raw/compile.log 2>&1
ma765/screen.test -test.v -test.run '^TestMA765' -test.timeout=210s >ma765/raw/matrix.log 2>&1
