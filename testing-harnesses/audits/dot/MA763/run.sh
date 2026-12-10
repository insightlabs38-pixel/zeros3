#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma763/tmp" MA763_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma763/source/{zeros3.go,ma763_test.go}
(cd ma763/source;go test -c -o ../screen.test)>ma763/raw/compile.log 2>&1
ma763/screen.test -test.v -test.run '^TestMA763' -test.timeout=210s >ma763/raw/matrix.log 2>&1
