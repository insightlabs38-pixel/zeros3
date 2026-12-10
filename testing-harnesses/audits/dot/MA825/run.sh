#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 600 9
if [ -f ma825/run.exit ] && [ "$(cat ma825/run.exit)" = 0 ];then exit 0;fi

trap 'rc=$?; printf "%s\n" "$rc" >ma825/run.exit.tmp; mv -f ma825/run.exit.tmp ma825/run.exit' EXIT
export MA825_NATURAL="$PWD/ma808/source/testing-harnesses/testdata/b2-seek"
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma825/tmp" MA825_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma825/source/{ma825_test.go,zeros3.go}
(cd ma825/source;go test -c -o ../screen.test)>ma825/raw/compile.log 2>&1
(cd ma825/source; ../screen.test -test.v -test.run '^TestMA825' -test.timeout=240s )>ma825/raw/matrix.log 2>&1
