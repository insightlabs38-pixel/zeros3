#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma814/run.exit.tmp; mv -f ma814/run.exit.tmp ma814/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma814/tmp" MA814_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma814/source/{ma814_test.go,zeros3.go}
(cd ma814/source;go test -c -o ../screen.test)>ma814/raw/compile.log 2>&1
(cd ma814/source; ../screen.test -test.v -test.run '^TestMA814' -test.timeout=300s )>ma814/raw/matrix.log 2>&1
