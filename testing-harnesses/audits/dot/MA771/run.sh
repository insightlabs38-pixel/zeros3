#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=off GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma771/tmp" MA771_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma771/source/{zeros3.go,ma771_test.go}
(cd ma771/source;go test -c -o ../screen.test)>ma771/raw/compile.log 2>&1
ma771/screen.test -test.v -test.run '^TestMA771' -test.timeout=210s >ma771/raw/matrix.log 2>&1
