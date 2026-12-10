#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma744/tmp" MA744_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma744/source/{zeros3.go,ma744_test.go}
(cd ma744/source;go test -c -o ../screen.test)>ma744/raw/compile.log 2>&1
ma744/screen.test -test.v -test.run '^TestMA744NativeProjection$' -test.timeout=210s >ma744/raw/matrix.log 2>&1
