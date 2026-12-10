#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma757/tmp" MA757_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma757/source/{zeros3.go,ma757_test.go}
(cd ma757/source;go test -c -o ../screen.test)>ma757/raw/compile.log 2>&1
ma757/screen.test -test.v -test.run '^TestMA757' -test.timeout=210s >ma757/raw/matrix.log 2>&1
