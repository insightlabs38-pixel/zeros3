#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma815/run.exit.tmp; mv -f ma815/run.exit.tmp ma815/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma815/tmp" MA815_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma815/source/{ma815_test.go,zeros3.go}
(cd ma815/source;go test -c -o ../screen.test)>ma815/raw/compile.log 2>&1
(cd ma815/source; ../screen.test -test.v -test.run '^TestMA815' -test.timeout=300s )>ma815/raw/matrix.log 2>&1
