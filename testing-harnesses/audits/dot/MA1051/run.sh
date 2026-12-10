#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1051/run.exit ] && [ "$(cat ma1051/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1051/run.exit.tmp; mv ma1051/run.exit.tmp ma1051/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1051/tmp"
cp ma879/pristine/*_test.go ma1051/src/
cp df6566/pristine/{go.mod,*_test.go} ma1051/src/
cp ma1051/{decode_test.go,receipt_test.go} ma1051/src/
python3 ma1051/generate.py
gofmt -w ma1051/src/{zeros3.go,decode_test.go,receipt_test.go}
sha256sum ma849/archives/{jq-1.7.tar.gz,jq-1.8.1.tar.gz,release-1.26.3.tar.gz,release-1.29.4.tar.gz,curl-8_15_0.tar.gz,curl-8_17_0.tar.gz} >ma1051/raw/input-pins.txt
(cd ma1051/src;go test -short -v -run '^TestMA1051NativeWhole$' -count=1 -timeout=270s)>ma1051/raw/matrix.log 2>&1
