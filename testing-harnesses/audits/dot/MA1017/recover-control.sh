#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1017/control.exit ] && [ "$(cat ma1017/control.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1017/control.exit.tmp; mv ma1017/control.exit.tmp ma1017/control.exit' EXIT
test -s ma1017/raw/matrix.log
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1017/tmp"
gofmt -w ma1017/src/ma1017_test.go
(cd ma1017/src;go test -short -v -run '^TestMA1017TranslatedWindows$/^controlled$' -count=1 -timeout=180s)>ma1017/raw/control.log 2>&1
