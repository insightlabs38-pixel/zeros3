#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1058/run.exit ] && [ "$(cat ma1058/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1058/run.exit.tmp; mv ma1058/run.exit.tmp ma1058/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1058/tmp"
cp df6566/pristine/{go.mod,zeros3.go} ma1058/src/
cp ma1058/receipt_test.go ma1058/src/ma1058_test.go
gofmt -w ma1058/src/*.go
(cd ma1058/src;go test -short -v -run '^TestMA1058(Proxy|Narrow)Exact$' -bench '^BenchmarkMA1058$' -benchtime=80ms -count=3 -timeout=185s)>ma1058/raw/matrix.log 2>&1
