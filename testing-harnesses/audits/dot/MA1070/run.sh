#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1070/run.exit ] && [ "$(cat ma1070/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1070/run.exit.tmp; mv ma1070/run.exit.tmp ma1070/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1070/tmp"
cp df6566/pristine/go.mod ma1070/src/
cp ma1070/receipt_test.go ma1070/src/ma1070_test.go
python3 ma1070/generate.py
gofmt -w ma1070/src/*.go
sha256sum ma808/inputs/{libarchive,git}.tar.gz >ma1070/raw/input-pins.txt
(cd ma1070/src;go test -short -v -run '^TestMA1070DecodeTraceExact$' -bench '^BenchmarkMA1070$' -benchtime=110ms -count=3 -timeout=200s)>ma1070/raw/matrix.log 2>&1
