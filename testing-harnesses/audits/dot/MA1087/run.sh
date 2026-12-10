#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1087/run.exit ] && [ "$(cat ma1087/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1087/run.exit.tmp; mv ma1087/run.exit.tmp ma1087/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1087/tmp"
cp df6566/pristine/go.mod ma1087/src/
cp ma1087/receipt_test.go ma1087/src/ma1087_test.go
python3 ma1087/generate.py
gofmt -w ma1087/src/*.go
sha256sum ma863/source/testdata/p7/{pa_brotli,pa_brotli_q6}.parquet >ma1087/raw/input-pins.txt
(cd ma1087/src;go test -short -v -run '^TestMA1087(RealPages|FiveShapes)$' -count=1 -timeout=220s)>ma1087/raw/matrix.log 2>&1
