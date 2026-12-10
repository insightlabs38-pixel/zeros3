#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma738/tmp" MA738_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma738/source/{zeros3.go,ma738_test.go}
(cd ma738/source;go test -c -o ../screen.test)>ma738/raw/compile.log 2>&1
ma738/screen.test -test.v -test.run '^TestMA738CheckpointSingleSource$' -test.timeout=190s >ma738/raw/matrix.log 2>&1
