#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma805/run.exit.tmp; mv -f ma805/run.exit.tmp ma805/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma805/tmp" MA805_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma805/source/{ma805_test.go,zeros3.go}
(cd ma805/source;go test -c -o ../screen.test)>ma805/raw/compile.log 2>&1
(cd ma805/source; ../screen.test -test.v -test.run '^TestMA805' -test.timeout=300s )>ma805/raw/matrix.log 2>&1
