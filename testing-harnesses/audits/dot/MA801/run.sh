#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma801/run.exit.tmp; mv -f ma801/run.exit.tmp ma801/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma801/tmp" MA801_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma801/source/{ma801_test.go,zeros3.go}
(cd ma801/source;go test -c -o ../screen.test)>ma801/raw/compile.log 2>&1
(cd ma801/source; ../screen.test -test.v -test.run '^TestMA801' -test.timeout=300s )>ma801/raw/matrix.log 2>&1
