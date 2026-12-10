#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma781/run.exit.tmp; mv -f ma781/run.exit.tmp ma781/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma781/tmp" MA781_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma781/source/ma781_test.go
(cd ma781/source;go test -c -o ../screen.test)>ma781/raw/compile.log 2>&1
ma781/screen.test -test.v -test.run '^TestMA781' -test.timeout=150s >ma781/raw/matrix.log 2>&1
