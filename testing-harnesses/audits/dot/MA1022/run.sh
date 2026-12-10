#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1022/run.exit ] && [ "$(cat ma1022/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1022/run.exit.tmp; mv ma1022/run.exit.tmp ma1022/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1022/tmp"
sha256sum ma849/archives/{jq-1.7.tar.gz,jq-1.8.1.tar.gz,release-1.26.3.tar.gz,release-1.29.4.tar.gz} >ma1022/raw/input-pins.txt
cp ma879/pristine/*_test.go ma1022/src/
cp df6566/pristine/{go.mod,*_test.go} ma1022/src/
python3 ma1022/generate.py
gofmt -w ma1022/src/{zeros3.go,ma1022_test.go}
(cd ma1022/src;go test -short -v -run '^TestMA1022TranslationCatalog$' -count=1 -timeout=350s)>ma1022/raw/matrix.log 2>&1
