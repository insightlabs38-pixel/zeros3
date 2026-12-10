#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1071/run.exit ] && [ "$(cat ma1071/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1071/run.exit.tmp; mv ma1071/run.exit.tmp ma1071/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1071/tmp"
cp df6566/pristine/go.mod ma1071/src/
cp ma1071/receipt_test.go ma1071/src/ma1071_test.go
python3 ma1071/generate.py
gofmt -w ma1071/src/*.go
sha256sum ma863/source/testdata/p7/{pa_brotli,pa_brotli_q6,pa_lz4_raw}.parquet >ma1071/raw/input-pins.txt
(cd ma1071/src;go test -short -v -run '^TestMA1071(RealPages|ValidLZ4OverlapTrace|NativeCost)$' -count=1 -timeout=220s)>ma1071/raw/matrix.log 2>&1
