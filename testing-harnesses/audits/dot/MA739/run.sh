#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma739/tmp" MA739_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma739/source/{zeros3.go,ma739_test.go}
(cd ma739/source;go test -c -o ../screen.test)>ma739/raw/compile.log 2>&1
ma739/screen.test -test.v -test.run '^TestMA739DecodeCapacity$' -test.timeout=200s >ma739/raw/matrix.log 2>&1
