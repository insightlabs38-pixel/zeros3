#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1084/run.exit ] && [ "$(cat ma1084/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?;echo "$r">ma1084/run.exit.tmp;mv ma1084/run.exit.tmp ma1084/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1084/tmp"
cp ma879/pristine/*_test.go ma1084/src/
cp df6566/pristine/{go.mod,*_test.go} ma1084/src/
cp ma1084/receipt_test.go ma1084/src/ma1084_test.go
python3 ma1084/generate.py
gofmt -w ma1084/src/{zeros3,ma1084_test}.go
sha256sum ma863/source/testdata/p7/{pa_brotli_q6,pa_lz4_raw}.parquet ma863/data/{wide_plain,wide_snappy}.parquet >ma1084/raw/input-pins.txt
(cd ma1084/src;go test -short -v -run '^TestMA1084(NativeRead|ExactLayouts)$' -count=1 -timeout=200s)>ma1084/raw/native.log 2>&1
(cd ma1084/src;go test -race -short -v -run '^TestMA1084(NativeRead|ExactLayouts)$' -count=1 -timeout=200s)>ma1084/raw/race.log 2>&1
