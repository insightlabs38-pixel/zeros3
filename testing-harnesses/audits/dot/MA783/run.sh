#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma783/run.exit.tmp; mv -f ma783/run.exit.tmp ma783/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=off GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma783/tmp" MA783_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma783/source/{ma783_test.go,zeros3.go}
(cd ma783/source;go test -c -o ../screen.test)>ma783/raw/compile.log 2>&1
ma783/screen.test -test.v -test.run '^TestMA783' -test.timeout=150s >ma783/raw/matrix.log 2>&1
