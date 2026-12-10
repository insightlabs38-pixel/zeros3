#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1043/run.exit ] && [ "$(cat ma1043/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1043/run.exit.tmp; mv ma1043/run.exit.tmp ma1043/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1043/tmp"
cp ma879/pristine/*_test.go ma1043/src/
cp df6566/pristine/{go.mod,*_test.go} ma1043/src/
cp ma1043/receipt_test.go ma1043/src/ma1043_test.go
python3 ma1043/generate.py
gofmt -w ma1043/src/{zeros3.go,ma1043_test.go}
(cd ma1043/src;go test -short -v -run '^TestMA1043(Table|Native)$' -bench '^BenchmarkMA1043$' -benchtime=55ms -count=3 -timeout=290s)>ma1043/raw/matrix.log 2>&1
