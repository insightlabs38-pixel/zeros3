#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1016/run.exit ] && [ "$(cat ma1016/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1016/run.exit.tmp; mv ma1016/run.exit.tmp ma1016/run.exit' EXIT
test "$(cat ma1009/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1016/tmp"
sha256sum ma849/archives/{jq-1.7.tar.gz,jq-1.8.1.tar.gz,release-1.26.3.tar.gz,release-1.29.4.tar.gz,curl-8_10_1.tar.gz,curl-8_17_0.tar.gz} >ma1016/raw/input-pins.txt
cp ma879/pristine/*_test.go ma1016/src/
cp df6566/pristine/{go.mod,*_test.go} ma1016/src/
cp ma1009/src/{zeros3.go,ma1009_test.go} ma1016/src/
gofmt -w ma1016/src/ma1016_test.go
(cd ma1016/src;go test -short -v -run '^TestMA1016DenserBitPatch$' -count=1 -timeout=300s)>ma1016/raw/matrix.log 2>&1
