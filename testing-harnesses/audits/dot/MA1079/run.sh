#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1079/run.exit ] && [ "$(cat ma1079/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?;echo "$r">ma1079/run.exit.tmp;mv ma1079/run.exit.tmp ma1079/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1079/tmp"
cp ma879/pristine/*_test.go ma1079/src/
cp df6566/pristine/{go.mod,*_test.go} ma1079/src/
cp ma1079/receipt_test.go ma1079/src/ma1079_test.go
python3 ma1079/generate.py
gofmt -w ma1079/src/{zeros3,ma1079_test}.go
sha256sum ma863/source/testdata/p7/{pa_brotli_q6,pa_lz4_raw}.parquet ma863/data/{wide_plain,wide_snappy}.parquet >ma1079/raw/input-pins.txt
(cd ma1079/src;go test -short -v -run '^TestMA1079(CutterStateExact|NativeEncode)$' -bench '^BenchmarkMA1079FixedWidths$' -benchtime=110ms -count=1 -timeout=210s)>ma1079/raw/native.log 2>&1
