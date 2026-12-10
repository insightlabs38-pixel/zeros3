#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma788/run.exit.tmp; mv -f ma788/run.exit.tmp ma788/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma788/tmp" MA788_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma788/source/{ma788_test.go,zeros3.go}
(cd ma788/source;go test -c -o ../screen.test)>ma788/raw/compile.log 2>&1
(cd ma788/source; ../screen.test -test.v -test.run '^TestMA788' -test.timeout=150s )>ma788/raw/matrix.log 2>&1
