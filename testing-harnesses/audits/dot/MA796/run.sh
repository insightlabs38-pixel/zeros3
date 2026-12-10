#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma796/run.exit.tmp; mv -f ma796/run.exit.tmp ma796/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma796/tmp" MA796_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma796/source/{ma796_test.go,zeros3.go}
(cd ma796/source;go test -c -o ../screen.test)>ma796/raw/compile.log 2>&1
(cd ma796/source; ../screen.test -test.v -test.run '^TestMA796' -test.timeout=150s )>ma796/raw/matrix.log 2>&1
