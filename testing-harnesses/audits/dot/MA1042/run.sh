#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1042/run.exit ] && [ "$(cat ma1042/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1042/run.exit.tmp; mv ma1042/run.exit.tmp ma1042/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1042/tmp"
cp df6566/pristine/go.mod ma1042/src/
cp ma1042/receipt_test.go ma1042/src/ma1042_test.go
python3 ma1042/generate.py
gofmt -w ma1042/src/*.go
(cd ma1042/src;go test -short -v -run '^TestMA1042Exact$' -bench '^BenchmarkMA1042$' -benchtime=130ms -count=3 -timeout=200s)>ma1042/raw/matrix.log 2>&1
