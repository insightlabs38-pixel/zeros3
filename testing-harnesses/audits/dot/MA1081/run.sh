#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1081/run.exit ] && [ "$(cat ma1081/run.exit)" = 0 ];then exit 0;fi
trap 'r=$?;echo "$r">ma1081/run.exit.tmp;mv ma1081/run.exit.tmp ma1081/run.exit' EXIT
test "$(git hash-object df6566/pristine/zeros3.go)" = ad201b7b62de76304dc5e85d80a3d9c9cb400a08
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1081/tmp"
cp ma879/pristine/*_test.go ma1081/src/
cp df6566/pristine/{go.mod,*_test.go} ma1081/src/
cp ma1081/receipt_test.go ma1081/src/ma1081_test.go
python3 ma1081/generate.py
gofmt -w ma1081/src/{zeros3,ma1081_test}.go
sha256sum ma863/data/{pa_rg500,wide_snappy}.parquet ma863/source/testdata/p7/pa_lz4_raw.parquet ma1080/fixtures/datapage_v2.snappy.parquet >ma1081/raw/input-pins.txt
diff -u --label a/zeros3.go --label b/zeros3.go df6566/pristine/zeros3.go ma1081/src/zeros3.go >ma1081/bulk-fixed-cursor.patch || [ "$?" = 1 ]
(cd ma1081/src;go test -short -v -run '^TestMA1081(Groups|SignedPacked)$' -count=1 -timeout=190s)>ma1081/raw/focused.log 2>&1
(cd ma1081/src;go test -race -short -v -run '^TestMA1081(Groups|SignedPacked)$' -count=1 -timeout=185s)>ma1081/raw/race.log 2>&1
(cd ma1081/src;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../tmp/zeros3-linux-amd64 zeros3.go)
(cd ma1081/src;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../tmp/zeros3-linux-arm64 zeros3.go)
sha256sum ma1081/tmp/zeros3-linux-* >ma1081/raw/binary-pins.txt
