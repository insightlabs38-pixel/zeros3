#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma819/run.exit.tmp; mv -f ma819/run.exit.tmp ma819/run.exit' EXIT
export MA819_SYNTH="$PWD/ma804/source/testing-harnesses/testdata/b2-seek" MA819_NATURAL="$PWD/ma808/source/testing-harnesses/testdata/b2-seek"
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma819/tmp" MA819_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma819/source/{ma819_test.go,zeros3.go}
(cd ma819/source;go test -c -o ../screen.test)>ma819/raw/compile.log 2>&1
(cd ma819/source; ../screen.test -test.v -test.run '^TestMA819' -test.timeout=300s )>ma819/raw/matrix.log 2>&1
