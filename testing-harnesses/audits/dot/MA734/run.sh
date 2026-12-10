#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma734/tmp" MA734_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma734/source/{zeros3.go,ma734_test.go}
(cd ma734/source;go test -c -o ../screen.test)>ma734/raw/compile.log 2>&1
ma734/screen.test -test.v -test.run '^TestMA734AuthenticNames$' -test.timeout=120s >ma734/raw/matrix.log 2>&1
