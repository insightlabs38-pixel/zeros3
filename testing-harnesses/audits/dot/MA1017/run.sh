#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1017/run.exit ] && [ "$(cat ma1017/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1017/run.exit.tmp; mv ma1017/run.exit.tmp ma1017/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1017/tmp"
sha256sum ma849/archives/jq-1.6.tar.gz >ma1017/raw/input-pins.txt
cp ma879/pristine/*_test.go ma1017/src/
cp df6566/pristine/{go.mod,*_test.go} ma1017/src/
python3 ma1017/generate.py
gofmt -w ma1017/src/{zeros3.go,ma1017_test.go}
(cd ma1017/src;go test -short -v -run '^TestMA1017TranslatedWindows$' -count=1 -timeout=270s)>ma1017/raw/matrix.log 2>&1
