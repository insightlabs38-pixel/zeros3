#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma779/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma779/tmp" MA779_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma779/source/ma779_test.go
(cd ma779/source;go test -c -o ../screen.test)>ma779/raw/compile.log 2>&1
ma779/screen.test -test.v -test.run '^TestMA779' -test.timeout=200s >ma779/raw/matrix.log 2>&1
