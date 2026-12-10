#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma784/run.exit.tmp; mv -f ma784/run.exit.tmp ma784/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma784/tmp" MA784_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma784/source/{ma784_test.go,zeros3.go}
(cd ma784/source;go test -c -o ../screen.test)>ma784/raw/compile.log 2>&1
ma784/screen.test -test.v -test.run '^TestMA784' -test.timeout=150s >ma784/raw/matrix.log 2>&1
