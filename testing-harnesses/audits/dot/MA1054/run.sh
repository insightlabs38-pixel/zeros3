#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1054/run.exit ] && [ "$(cat ma1054/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1054/run.exit.tmp; mv ma1054/run.exit.tmp ma1054/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1054/tmp"
cp df6566/pristine/{go.mod,zeros3.go} ma1054/src/
cp ma1054/receipt_test.go ma1054/src/ma1054_test.go
python3 ma1054/generate.py
gofmt -w ma1054/src/*.go
(cd ma1054/src;go test -short -v -run '^TestMA1054(Index|Rows)Exact$' -bench '^BenchmarkMA1054$' -benchtime=65ms -count=3 -timeout=175s)>ma1054/raw/matrix.log 2>&1
