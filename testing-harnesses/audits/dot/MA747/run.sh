#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma747/tmp" MA747_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma747/source/{zeros3.go,ma747_test.go}
(cd ma747/source;go test -c -o ../screen.test)>ma747/raw/compile.log 2>&1
ma747/screen.test -test.v -test.run '^TestMA747' -test.timeout=160s >ma747/raw/matrix.log 2>&1
