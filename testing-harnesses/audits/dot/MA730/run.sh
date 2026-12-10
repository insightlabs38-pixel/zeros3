#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma730/tmp" MA730_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma730/source/{zeros3.go,ma730_test.go}
(cd ma730/source;go test -c -o ../screen.test)>ma730/raw/compile.log 2>&1
ma730/screen.test -test.v -test.run '^TestMA730HistoryKeyReuse$' -test.timeout=120s >ma730/raw/matrix.log 2>&1
