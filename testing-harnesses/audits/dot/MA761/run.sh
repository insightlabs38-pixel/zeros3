#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma761/tmp" MA761_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma761/source/{zeros3.go,ma761_test.go}
(cd ma761/source;go test -c -o ../screen.test)>ma761/raw/compile.log 2>&1
ma761/screen.test -test.v -test.run '^TestMA761' -test.timeout=210s >ma761/raw/matrix.log 2>&1
