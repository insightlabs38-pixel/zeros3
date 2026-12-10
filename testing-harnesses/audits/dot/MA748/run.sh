#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma748/tmp" MA748_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma748/source/{zeros3.go,ma748_test.go}
(cd ma748/source;go test -c -o ../screen.test)>ma748/raw/compile.log 2>&1
ma748/screen.test -test.v -test.run '^TestMA748' -test.timeout=170s >ma748/raw/matrix.log 2>&1
