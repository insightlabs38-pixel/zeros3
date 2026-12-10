#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma820/run.exit.tmp; mv -f ma820/run.exit.tmp ma820/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma820/tmp" MA820_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma820/source/{ma820_test.go,zeros3.go}
(cd ma820/source;go test -c -o ../screen.test)>ma820/raw/compile.log 2>&1
(cd ma820/source; ../screen.test -test.v -test.run '^TestMA820' -test.timeout=240s )>ma820/raw/matrix.log 2>&1
