#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma785/run-final.exit.tmp; mv -f ma785/run-final.exit.tmp ma785/run-final.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma785/tmp" MA785_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma785/source/{ma785_test.go,zeros3.go}
(cd ma785/source;go test -c -o ../screen.test)>ma785/raw/compile.log 2>&1
ma785/screen.test -test.v -test.run '^TestMA785' -test.timeout=150s >ma785/raw/matrix.log 2>&1
