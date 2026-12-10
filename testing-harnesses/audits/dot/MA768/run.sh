#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=off GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma768/tmp" MA768_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma768/source/{zeros3.go,ma768_test.go}
(cd ma768/source;go test -c -o ../screen.test)>ma768/raw/compile.log 2>&1
ma768/screen.test -test.v -test.run '^TestMA768' -test.timeout=210s >ma768/raw/matrix.log 2>&1
