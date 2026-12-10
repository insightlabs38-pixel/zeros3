#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma786/run-verified.exit.tmp; mv -f ma786/run-verified.exit.tmp ma786/run-verified.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma786/tmp" MA786_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma786/source/{ma786_test.go,zeros3.go}
(cd ma786/source;go test -c -o ../screen.test)>ma786/raw/compile.log 2>&1
ma786/screen.test -test.v -test.run '^TestMA786' -test.timeout=150s >ma786/raw/matrix.log 2>&1
