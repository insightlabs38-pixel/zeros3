#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 1200 9
if [ -f ma836/run.exit ] && [ "$(cat ma836/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?;echo "$r" >ma836/run.exit.tmp;mv ma836/run.exit.tmp ma836/run.exit' EXIT
test "$(cat ma833/qualify.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma836/tmp"
python ma836/generate.py
gofmt -w ma836/src/{zeros3.go,ma836_test.go}
(cd ma836/src;go test -c -o ../screen.test)>ma836/raw/compile.log 2>&1
(cd ma836/src;../screen.test -test.run '^TestMA836ResolveReuseRealPacks$' -test.v -test.timeout=160s)>ma836/raw/matrix.log 2>&1
