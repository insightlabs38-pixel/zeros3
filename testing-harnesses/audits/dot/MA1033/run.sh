#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1033/run.exit ] && [ "$(cat ma1033/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1033/run.exit.tmp; mv ma1033/run.exit.tmp ma1033/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1033/tmp"
cp ma879/pristine/*_test.go ma1033/src/
cp df6566/pristine/{go.mod,*_test.go} ma1033/src/
cp ma1033/receipt_test.go ma1033/src/ma1033_test.go
python3 ma1033/generate.py
gofmt -w ma1033/src/{zeros3.go,ma1033_test.go} ma1033/clean.go.txt
diff -u --label a/zeros3.go --label b/zeros3.go df6566/pristine/zeros3.go ma1033/clean.go.txt >ma1033/change.patch || [ "$?" = 1 ]
(cd ma1033/src;go test -short -v -run '^TestMA1033(RefineExact|GraphExact)$' -bench '^BenchmarkMA1033$' -benchtime=90ms -count=1 -timeout=250s)>ma1033/raw/matrix.log 2>&1
