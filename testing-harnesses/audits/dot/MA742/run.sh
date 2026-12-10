#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma742/tmp" MA742_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma742/source/ma742_test.go
(cd ma742/source;go test -c -o ../screen.test)>ma742/raw/compile.log 2>&1
ma742/screen.test -test.v -test.run '^TestMA742ProjectedHistory$' -test.timeout=200s >ma742/raw/matrix.log 2>&1
