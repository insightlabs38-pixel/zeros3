#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma766/tmp" MA766_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma766/source/{zeros3.go,ma766_test.go}
(cd ma766/source;go test -c -o ../screen.test)>ma766/raw/compile.log 2>&1
ma766/screen.test -test.v -test.run '^TestMA766' -test.timeout=210s >ma766/raw/matrix.log 2>&1
