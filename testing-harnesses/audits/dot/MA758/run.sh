#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma758/tmp" MA758_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma758/source/{zeros3.go,ma758_test.go}
(cd ma758/source;go test -c -o ../screen.test)>ma758/raw/compile.log 2>&1
ma758/screen.test -test.v -test.run '^TestMA758' -test.timeout=210s >ma758/raw/matrix.log 2>&1
