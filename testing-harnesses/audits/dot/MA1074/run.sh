#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1074/run.exit ] && [ "$(cat ma1074/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1074/run.exit.tmp; mv ma1074/run.exit.tmp ma1074/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1074/tmp"
cp df6566/pristine/{go.mod,zeros3.go} ma1074/src/
cp ma1074/receipt_test.go ma1074/src/ma1074_test.go
python3 ma1074/generate.py
gofmt -w ma1074/src/*.go
(cd ma1074/src;go test -short -v -run '^TestMA1074Exact$' -bench '^BenchmarkMA1074$' -benchtime=110ms -count=3 -timeout=190s)>ma1074/raw/matrix.log 2>&1
