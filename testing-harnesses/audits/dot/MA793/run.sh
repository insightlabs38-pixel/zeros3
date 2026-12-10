#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma793/run.exit.tmp; mv -f ma793/run.exit.tmp ma793/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma793/tmp" MA793_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma793/source/{ma793_test.go,zeros3.go}
(cd ma793/source;go test -c -o ../screen.test)>ma793/raw/compile.log 2>&1
(cd ma793/source; ../screen.test -test.v -test.run '^TestMA793' -test.timeout=150s )>ma793/raw/matrix.log 2>&1
