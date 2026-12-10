#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=off GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma772/tmp" MA772_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma772/source/{zeros3.go,ma772_test.go}
(cd ma772/source;go test -c -o ../screen.test)>ma772/raw/compile.log 2>&1
ma772/screen.test -test.v -test.run '^TestMA772' -test.timeout=210s >ma772/raw/matrix.log 2>&1
