#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma756/tmp" MA756_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma756/source/ma756_test.go
(cd ma756/source;go test -c -o ../screen.test)>ma756/raw/compile.log 2>&1
ma756/screen.test -test.v -test.run '^TestMA756' -test.timeout=200s >ma756/raw/matrix.log 2>&1
