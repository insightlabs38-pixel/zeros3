#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1034/run.exit ] && [ "$(cat ma1034/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1034/run.exit.tmp; mv ma1034/run.exit.tmp ma1034/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1034/tmp"
cp df6566/pristine/{go.mod,zeros3.go} ma1034/src/
cp ma1034/receipt_test.go ma1034/src/ma1034_test.go
python3 ma1034/generate.py
sha256sum ma849/archives/*.gz >ma1034/raw/input-pins.txt
gofmt -w ma1034/src/*test.go
(cd ma1034/src;go test -short -v -run '^TestMA1034RankExact$' -bench '^BenchmarkMA1034$' -benchtime=75ms -count=3 -timeout=170s)>ma1034/raw/matrix.log 2>&1
