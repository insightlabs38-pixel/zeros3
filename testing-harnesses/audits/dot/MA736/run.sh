#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma736/tmp" MA736_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma736/source/{zeros3.go,ma736_test.go}
(cd ma736/source;go test -c -o ../screen.test)>ma736/raw/compile.log 2>&1
ma736/screen.test -test.v -test.run '^TestMA736FusedRoots$' -test.timeout=210s >ma736/raw/matrix.log 2>&1
