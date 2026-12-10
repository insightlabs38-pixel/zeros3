#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma774/tmp" MA774_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma774/source/{zeros3.go,ma774_test.go}
(cd ma774/source;go test -c -o ../screen.test)>ma774/raw/compile.log 2>&1
ma774/screen.test -test.v -test.run '^TestMA774' -test.timeout=220s >ma774/raw/matrix.log 2>&1
