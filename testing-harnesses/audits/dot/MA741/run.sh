#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma741/tmp" MA741_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma741/source/{zeros3.go,ma741_test.go}
(cd ma741/source;go test -c -o ../screen.test)>ma741/raw/compile.log 2>&1
ma741/screen.test -test.v -test.run '^TestMA741DecodeCapacity$' -test.timeout=200s >ma741/raw/matrix.log 2>&1
