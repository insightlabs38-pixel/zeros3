#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/.."; d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma728/tmp" MA728_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma728/source/ma728*.go
(cd ma728/source;go test -c -o ../screen.test)>ma728/raw/compile.log 2>&1
ma728/screen.test -test.v -test.run '^TestMA728' -test.timeout=130s >ma728/raw/matrix.log 2>&1
