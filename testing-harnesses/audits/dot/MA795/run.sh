#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma795/run.exit.tmp; mv -f ma795/run.exit.tmp ma795/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma795/tmp" MA795_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma795/source/{ma795_test.go,zeros3.go}
(cd ma795/source;go test -c -o ../screen.test)>ma795/raw/compile.log 2>&1
(cd ma795/source; ../screen.test -test.v -test.run '^TestMA795' -test.timeout=150s )>ma795/raw/matrix.log 2>&1
