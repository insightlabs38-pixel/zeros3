#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1068/run.exit ] && [ "$(cat ma1068/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1068/run.exit.tmp; mv ma1068/run.exit.tmp ma1068/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1068/tmp"
cp ma879/pristine/*_test.go ma1068/src/
cp df6566/pristine/{go.mod,*_test.go} ma1068/src/
cp ma1068/{receipt_test.go,tape_test.go} ma1068/src/
python3 ma1068/generate.py
gofmt -w ma1068/src/{zeros3.go,receipt_test.go,tape_test.go}
(cd ma1068/src;go test -short -v -run '^TestMA1068(Tape|PackedWindowReuse)$' -count=1 -timeout=240s)>ma1068/raw/matrix.log 2>&1
