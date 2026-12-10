#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1024/run.exit ] && [ "$(cat ma1024/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1024/run.exit.tmp; mv ma1024/run.exit.tmp ma1024/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1024/tmp"
sha256sum ma849/archives/{jq-1.7.tar.gz,jq-1.8.1.tar.gz,release-1.26.3.tar.gz,release-1.29.4.tar.gz} >ma1024/raw/input-pins.txt
cp ma879/pristine/*_test.go ma1024/src/
cp df6566/pristine/{go.mod,*_test.go} ma1024/src/
python3 ma1024/generate.py
gofmt -w ma1024/src/{zeros3.go,ma1024_test.go}
(cd ma1024/src;go test -short -v -run '^TestMA1024TranslationSizes$' -count=1 -timeout=350s)>ma1024/raw/matrix.log 2>&1
