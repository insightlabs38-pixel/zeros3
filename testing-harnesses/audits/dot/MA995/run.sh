#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma995/run.exit ] && [ "$(cat ma995/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma995/run.exit.tmp; mv ma995/run.exit.tmp ma995/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma995/tmp"
sha256sum -c ma992/raw/fixture-pins.txt >ma995/raw/input-pins.txt
cp ma879/pristine/*_test.go ma995/src/
cp df6566/pristine/{go.mod,*_test.go} ma995/src/
python3 ma995/generate.py
gofmt -w ma995/src/{zeros3.go,ma995_test.go}
(cd ma995/src;go test -short -run '^TestMA995NarrowExactMap$' -count=1 -v -timeout=220s)>ma995/raw/matrix.log 2>&1
