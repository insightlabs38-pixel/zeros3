#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma813/run.exit.tmp; mv -f ma813/run.exit.tmp ma813/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma813/tmp" MA813_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma813/source/{ma813_test.go,zeros3.go}
(cd ma813/source;go test -c -o ../screen.test)>ma813/raw/compile.log 2>&1
(cd ma813/source; ../screen.test -test.v -test.run '^TestMA813' -test.timeout=300s )>ma813/raw/matrix.log 2>&1
