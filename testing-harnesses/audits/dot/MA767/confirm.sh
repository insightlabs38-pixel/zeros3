#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=1 GOGC=off GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma767/tmp" MA767_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma767/source/{zeros3.go,ma767_test.go}
(cd ma767/source;go test -c -o ../screen.test)>ma767/raw/compile.log 2>&1
ma767/screen.test -test.v -test.run '^TestMA767' -test.timeout=210s >ma767/raw/matrix.log 2>&1
