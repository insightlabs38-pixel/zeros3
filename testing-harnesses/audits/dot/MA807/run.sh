#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma807/run.exit.tmp; mv -f ma807/run.exit.tmp ma807/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma807/tmp" MA807_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma807/source/{ma807_test.go,zeros3.go}
(cd ma807/source;go test -c -o ../screen.test)>ma807/raw/compile.log 2>&1
(cd ma807/source; ../screen.test -test.v -test.run '^TestMA807' -test.timeout=300s )>ma807/raw/matrix.log 2>&1
