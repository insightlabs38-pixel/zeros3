#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma791/run.exit.tmp; mv -f ma791/run.exit.tmp ma791/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma791/tmp" MA791_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma791/source/{ma791_test.go,zeros3.go}
(cd ma791/source;go test -c -o ../screen.test)>ma791/raw/compile.log 2>&1
(cd ma791/source; ../screen.test -test.v -test.run '^TestMA791' -test.timeout=150s )>ma791/raw/matrix.log 2>&1
