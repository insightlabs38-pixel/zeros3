#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma789/run.exit.tmp; mv -f ma789/run.exit.tmp ma789/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma789/tmp" MA789_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma789/source/ma789_test.go
(cd ma789/source;go test -c -o ../screen.test)>ma789/raw/compile.log 2>&1
ma789/screen.test -test.v -test.run '^TestMA789' -test.timeout=150s >ma789/raw/matrix.log 2>&1
