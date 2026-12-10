#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma782/run-final.exit.tmp; mv -f ma782/run-final.exit.tmp ma782/run-final.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma782/tmp" MA782_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma782/source/ma782_test.go
(cd ma782/source;go test -c -o ../screen.test)>ma782/raw/compile.log 2>&1
ma782/screen.test -test.v -test.run '^TestMA782' -test.timeout=200s >ma782/raw/matrix.log 2>&1
