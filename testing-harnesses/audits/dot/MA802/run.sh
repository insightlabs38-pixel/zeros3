#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma802/run.exit.tmp; mv -f ma802/run.exit.tmp ma802/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma802/tmp" MA802_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma802/source/{ma802_test.go,zeros3.go}
(cd ma802/source;go test -c -o ../screen.test)>ma802/raw/compile.log 2>&1
(cd ma802/source; ../screen.test -test.v -test.run '^TestMA802' -test.timeout=300s )>ma802/raw/matrix.log 2>&1
