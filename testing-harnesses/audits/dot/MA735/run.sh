#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma735/tmp" MA735_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma735/source/{zeros3.go,ma735_test.go}
(cd ma735/source;go test -c -o ../screen.test)>ma735/raw/compile.log 2>&1
ma735/screen.test -test.v -test.run '^TestMA735CheckpointLocality$' -test.timeout=190s >ma735/raw/matrix.log 2>&1
