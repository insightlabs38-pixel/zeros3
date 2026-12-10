#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma753/tmp" MA753_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma753/source/{zeros3.go,ma753_test.go}
(cd ma753/source;go test -c -o ../screen.test)>ma753/raw/compile.log 2>&1
ma753/screen.test -test.v -test.run '^TestMA753' -test.timeout=210s >ma753/raw/matrix.log 2>&1
