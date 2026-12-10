#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma746/tmp" MA746_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma746/source/{zeros3.go,ma746_test.go,ma746_id_test.go}
(cd ma746/source;go test -c -o ../screen.test)>ma746/raw/compile.log 2>&1
ma746/screen.test -test.v -test.run '^TestMA746' -test.timeout=210s >ma746/raw/matrix.log 2>&1
