#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 600 9
if [ -f ma832/run.exit ] && [ "$(cat ma832/run.exit)" = 0 ];then exit 0;fi

trap 'rc=$?; printf "%s\n" "$rc" >ma832/run.exit.tmp; mv -f ma832/run.exit.tmp ma832/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma832/tmp" MA832_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma832/source/{ma832_test.go,zeros3.go}
(cd ma832/source;go test -c -o ../screen.test)>ma832/raw/compile.log 2>&1
(cd ma832/source; ../screen.test -test.v -test.run '^TestMA832' -test.timeout=240s )>ma832/raw/matrix.log 2>&1
