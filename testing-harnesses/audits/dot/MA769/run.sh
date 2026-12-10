#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=off GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma769/tmp" MA769_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma769/source/{zeros3.go,ma769_test.go}
(cd ma769/source;go test -c -o ../screen.test)>ma769/raw/compile.log 2>&1
ma769/screen.test -test.v -test.run '^TestMA769' -test.timeout=210s >ma769/raw/matrix.log 2>&1
