#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1005/run.exit ] && [ "$(cat ma1005/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1005/run.exit.tmp; mv ma1005/run.exit.tmp ma1005/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1005/tmp"
{ sha256sum -c ma990/raw/fixture-pins.txt; sha256sum -c ma992/raw/fixture-pins.txt; } >ma1005/raw/input-pins.txt
cp ma879/pristine/*_test.go ma1005/src/
cp df6566/pristine/{go.mod,*_test.go} ma1005/src/
python3 ma1005/generate.py
gofmt -w ma1005/src/{zeros3.go,ma1005_test.go}
(cd ma1005/src;go test -short -v -run '^TestMA1005(ShiftedSource|NativeBitPatch)$' -count=1 -timeout=270s)>ma1005/raw/matrix.log 2>&1
