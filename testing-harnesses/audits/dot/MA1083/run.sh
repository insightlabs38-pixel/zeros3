#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1083/run.exit ] && [ "$(cat ma1083/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?;echo "$r">ma1083/run.exit.tmp;mv ma1083/run.exit.tmp ma1083/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1083/tmp"
cp ma879/pristine/*_test.go ma1083/src/
cp df6566/pristine/{go.mod,*_test.go} ma1083/src/
cp ma1083/receipt_test.go ma1083/src/ma1083_test.go
test -s ma1081/src/zeros3.go
python3 ma1083/generate.py
gofmt -w ma1083/src/{zeros3,ma1083_test}.go
sha256sum ma863/source/testdata/p7/{pa_brotli_q6,pa_lz4_raw}.parquet ma863/data/{wide_plain,wide_snappy}.parquet >ma1083/raw/input-pins.txt
(cd ma1083/src;go test -short -v -run '^TestMA1083(NativeRead|SeekGroups)$' -count=1 -timeout=200s)>ma1083/raw/native.log 2>&1
(cd ma1083/src;go test -race -short -v -run '^TestMA1083(NativeRead|SeekGroups)$' -count=1 -timeout=200s)>ma1083/raw/race.log 2>&1
