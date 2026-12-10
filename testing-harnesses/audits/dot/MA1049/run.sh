#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1049/run.exit ] && [ "$(cat ma1049/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1049/run.exit.tmp; mv ma1049/run.exit.tmp ma1049/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1049/tmp"
cp df6566/pristine/go.mod ma1049/src/
cp ma1049/receipt_test.go ma1049/src/ma1049_test.go
python3 ma1049/generate.py
gofmt -w ma1049/src/*.go
(cd ma1049/src;go test -short -v -run '^TestMA1049PageOrderExact$' -bench '^BenchmarkMA1049$' -benchtime=85ms -count=3 -timeout=190s)>ma1049/raw/matrix.log 2>&1
