#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma776/run-final.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=off GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma776/tmp" MA776_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma776/source/{zeros3.go,ma776_test.go}
(cd ma776/source;go test -c -o ../screen.test)>ma776/raw/compile.log 2>&1
ma776/screen.test -test.v -test.run '^TestMA776' -test.timeout=210s >ma776/raw/matrix.log 2>&1
