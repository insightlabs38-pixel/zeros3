#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1062/run.exit ] && [ "$(cat ma1062/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1062/run.exit.tmp; mv ma1062/run.exit.tmp ma1062/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
(cd lr403;sha256sum -c raw/input-pins.txt)
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1062/tmp"
cp df6566/pristine/{go.mod,zeros3.go} ma1062/src/
cp ma1062/receipt_test.go ma1062/src/ma1062_test.go
python3 ma1062/generate.py
gofmt -w ma1062/src/*test.go
(cd ma1062/src;go test -short -v -run '^TestMA1062ExactFPE$' -bench '^BenchmarkMA1062$' -benchtime=100ms -count=3 -timeout=185s)>ma1062/raw/matrix.log 2>&1
