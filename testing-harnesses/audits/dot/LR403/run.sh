#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f lr403/run.exit ] && [ "$(cat lr403/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >lr403/run.exit.tmp; mv lr403/run.exit.tmp lr403/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
(cd lr403; sha256sum -c raw/input-pins.txt)
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/lr403/tmp"
cp df6566/pristine/{go.mod,zeros3.go} lr403/src/
cp lr403/receipt_test.go lr403/src/lr403_test.go
gofmt -w lr403/src/lr403_test.go
(cd lr403/src;go test -short -v -run '^TestLR403CheckpointWindows$' -count=1 -timeout=170s)>lr403/raw/matrix.log 2>&1
