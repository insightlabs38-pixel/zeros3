#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=off GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma775/tmp" MA775_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma775/source/{zeros3.go,ma775_test.go}
(cd ma775/source;go test -c -o ../screen.test)>ma775/raw/compile.log 2>&1
ma775/screen.test -test.v -test.run '^TestMA775' -test.timeout=210s >ma775/raw/matrix.log 2>&1
