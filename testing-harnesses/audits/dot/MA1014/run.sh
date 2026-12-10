#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1014/run.exit ] && [ "$(cat ma1014/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1014/run.exit.tmp; mv ma1014/run.exit.tmp ma1014/run.exit' EXIT
test "$(cat ma1009/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1014/tmp"
sha256sum ma849/archives/{curl-8_10_1.tar.gz,curl-8_17_0.tar.gz,jq-1.6.tar.gz,release-1.29.4.tar.gz} df6566/pristine/zeros3.go >ma1014/raw/input-pins.txt
cp ma879/pristine/*_test.go ma1014/src/
cp df6566/pristine/{go.mod,*_test.go} ma1014/src/
python3 ma1014/generate.py
gofmt -w ma1014/src/{zeros3.go,ma1009_test.go,ma1014_test.go}
(cd ma1014/src;go test -short -v -run '^TestMA1014FilterHoldout$' -count=1 -timeout=340s)>ma1014/raw/matrix.log 2>&1
