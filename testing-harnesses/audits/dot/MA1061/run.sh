#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1061/run.exit ] && [ "$(cat ma1061/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1061/run.exit.tmp; mv ma1061/run.exit.tmp ma1061/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
(cd lr403;sha256sum -c raw/input-pins.txt)
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1061/tmp"
cp ma879/pristine/*_test.go ma1061/src/
cp df6566/pristine/{go.mod,*_test.go} ma1061/src/
cp ma1061/receipt_test.go ma1061/src/ma1061_test.go
python3 ma1061/generate.py
gofmt -w ma1061/src/{zeros3.go,ma1061_test.go}
(cd ma1061/src;go test -short -v -run '^TestMA1061(CaptureBounds|PackedNumericApply)$' -count=1 -timeout=220s)>ma1061/raw/matrix.log 2>&1
