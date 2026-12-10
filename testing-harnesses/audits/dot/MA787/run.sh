#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma787/run.exit.tmp; mv -f ma787/run.exit.tmp ma787/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma787/tmp" MA787_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma787/source/{ma787_test.go,zeros3.go}
(cd ma787/source;go test -c -o ../screen.test)>ma787/raw/compile.log 2>&1
(cd ma787/source; ../screen.test -test.v -test.run '^TestMA787' -test.timeout=150s )>ma787/raw/matrix.log 2>&1
