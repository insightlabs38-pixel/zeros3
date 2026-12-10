#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma729/tmp" MA729_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma729/source/ma729_test.go
(cd ma729/source;go test -c -o ../screen.test)>ma729/raw/compile.log 2>&1
ma729/screen.test -test.v -test.run '^TestMA729RestartPrefixes$' -test.timeout=120s >ma729/raw/matrix.log 2>&1
