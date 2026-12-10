#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma816/run.exit.tmp; mv -f ma816/run.exit.tmp ma816/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma816/tmp" MA816_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma816/source/{ma816_test.go,zeros3.go}
(cd ma816/source;go test -c -o ../screen.test)>ma816/raw/compile.log 2>&1
(cd ma816/source; ../screen.test -test.v -test.run '^TestMA816' -test.timeout=300s )>ma816/raw/matrix.log 2>&1
