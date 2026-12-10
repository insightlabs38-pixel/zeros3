#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma804/run.exit.tmp; mv -f ma804/run.exit.tmp ma804/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma804/tmp" MA804_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma804/source/{ma804_test.go,zeros3.go}
(cd ma804/source;go test -c -o ../screen.test)>ma804/raw/compile.log 2>&1
(cd ma804/source; ../screen.test -test.v -test.run '^TestMA804' -test.timeout=300s )>ma804/raw/matrix.log 2>&1
