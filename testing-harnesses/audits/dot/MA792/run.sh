#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma792/run.exit.tmp; mv -f ma792/run.exit.tmp ma792/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma792/tmp" MA792_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma792/source/{ma792_test.go,zeros3.go}
(cd ma792/source;go test -c -o ../screen.test)>ma792/raw/compile.log 2>&1
ma792/screen.test -test.v -test.run '^TestMA792' -test.timeout=150s >ma792/raw/matrix.log 2>&1
