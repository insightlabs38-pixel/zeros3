#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 1200 9
if [ -f ma835/run.exit ] && [ "$(cat ma835/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?;echo "$r" >ma835/run.exit.tmp;mv ma835/run.exit.tmp ma835/run.exit' EXIT
test "$(cat ma833/qualify.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma835/tmp"
python ma835/generate.py
gofmt -w ma835/src/{zeros3.go,ma835_test.go}
(cd ma835/src;go test -c -o ../screen.test)>ma835/raw/compile.log 2>&1
(cd ma835/src;../screen.test -test.run '^TestMA835ResolveReuseRealPacks$' -test.v -test.timeout=160s)>ma835/raw/matrix.log 2>&1
