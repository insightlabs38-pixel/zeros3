#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma770/tmp"
gofmt -w ma770/source/ma770_test.go
(cd ma770/source;go test -c -o ../screen.test)>ma770/raw/compile.log 2>&1
ma770/screen.test -test.v -test.run '^TestMA770' -test.timeout=210s >ma770/raw/matrix.log 2>&1
