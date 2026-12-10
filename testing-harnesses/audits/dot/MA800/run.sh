#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma800/run.exit.tmp; mv -f ma800/run.exit.tmp ma800/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma800/tmp" MA800_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma800/source/{ma800_test.go,zeros3.go}
(cd ma800/source;go test -c -o ../screen.test)>ma800/raw/compile.log 2>&1
(cd ma800/source; ../screen.test -test.v -test.run '^TestMA800' -test.timeout=150s )>ma800/raw/matrix.log 2>&1
