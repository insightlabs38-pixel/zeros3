#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma777/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=off GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma777/tmp" MA777_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma777/source/{zeros3.go,ma777_test.go}
(cd ma777/source;go test -c -o ../screen.test)>ma777/raw/compile.log 2>&1
ma777/screen.test -test.v -test.run '^TestMA777' -test.timeout=210s >ma777/raw/matrix.log 2>&1
