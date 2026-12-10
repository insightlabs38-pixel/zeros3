#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma755/tmp" MA755_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma755/source/{zeros3.go,ma755_test.go}
(cd ma755/source;go test -c -o ../screen.test)>ma755/raw/compile.log 2>&1
ma755/screen.test -test.v -test.run '^TestMA755' -test.timeout=210s >ma755/raw/matrix.log 2>&1
