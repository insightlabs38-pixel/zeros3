#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=off GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma773/tmp" MA773_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma773/source/{zeros3.go,ma773_test.go}
(cd ma773/source;go test -c -o ../screen.test)>ma773/raw/compile.log 2>&1
ma773/screen.test -test.v -test.run '^TestMA773' -test.timeout=210s >ma773/raw/matrix.log 2>&1
