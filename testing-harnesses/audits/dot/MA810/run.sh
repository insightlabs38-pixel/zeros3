#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma810/run.exit.tmp; mv -f ma810/run.exit.tmp ma810/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma810/tmp" MA810_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma810/source/{ma810_test.go,zeros3.go}
(cd ma810/source;go test -c -o ../screen.test)>ma810/raw/compile.log 2>&1
(cd ma810/source; ../screen.test -test.v -test.run '^TestMA810' -test.timeout=300s )>ma810/raw/matrix.log 2>&1
