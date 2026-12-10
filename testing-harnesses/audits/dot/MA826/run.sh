#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 600 9
if [ -f ma826/run.exit ] && [ "$(cat ma826/run.exit)" = 0 ];then exit 0;fi

trap 'rc=$?; printf "%s\n" "$rc" >ma826/run.exit.tmp; mv -f ma826/run.exit.tmp ma826/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma826/tmp" MA826_NAMES="$PWD/ma724/raw/names.txt"
gofmt -w ma826/source/{ma826_test.go,zeros3.go}
(cd ma826/source;go test -c -o ../screen.test)>ma826/raw/compile.log 2>&1
(cd ma826/source; ../screen.test -test.v -test.run '^TestMA826' -test.timeout=240s )>ma826/raw/matrix.log 2>&1
