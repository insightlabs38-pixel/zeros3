#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma803/run.exit.tmp; mv -f ma803/run.exit.tmp ma803/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma803/tmp" MA803_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma803/source/{ma803_test.go,zeros3.go}
(cd ma803/source;go test -c -o ../screen.test)>ma803/raw/compile.log 2>&1
(cd ma803/source; ../screen.test -test.v -test.run '^TestMA803' -test.timeout=300s )>ma803/raw/matrix.log 2>&1
