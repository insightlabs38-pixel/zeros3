#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1077/run.exit ] && [ "$(cat ma1077/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?;echo "$r">ma1077/run.exit.tmp;mv ma1077/run.exit.tmp ma1077/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1077/tmp"
cp ma879/pristine/*_test.go ma1077/src/
cp df6566/pristine/{go.mod,*_test.go} ma1077/src/
cp ma1077/receipt_test.go ma1077/src/ma1077_test.go
python3 ma1077/generate.py
gofmt -w ma1077/src/{zeros3,ma1077_test}.go
sha256sum ma863/source/testdata/p7/{pa_brotli_q6,pa_lz4_raw}.parquet ma863/data/{wide_plain,wide_snappy}.parquet >ma1077/raw/input-pins.txt
(cd ma1077/src;go test -short -v -run '^TestMA1077(NativeRead|V2Assembly)$' -count=1 -timeout=200s)>ma1077/raw/native.log 2>&1
(cd ma1077/src;go test -race -short -v -run '^TestMA1077(NativeRead|V2Assembly)$' -count=1 -timeout=200s)>ma1077/raw/race.log 2>&1
