#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma993/run.exit ] && [ "$(cat ma993/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma993/run.exit.tmp; mv ma993/run.exit.tmp ma993/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma993/tmp"
sha256sum -c ma990/raw/fixture-pins.txt >ma993/raw/input-pins.txt
cp ma879/pristine/*_test.go ma993/src/
cp df6566/pristine/{go.mod,*_test.go} ma993/src/
python3 ma993/generate.py
gofmt -w ma993/src/{zeros3.go,ma993_test.go}
(cd ma993/src;go test -short -run '^TestMA993ExecutableReplay$' -count=1 -v -timeout=270s)>ma993/raw/matrix.log 2>&1
