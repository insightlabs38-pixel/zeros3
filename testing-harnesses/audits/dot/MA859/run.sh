#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 1200 9
if [ -f ma859/qualify.exit ] && [ "$(cat ma859/qualify.exit)" = 0 ];then exit 0;fi
trap 'rc=$?;printf "%s\n" "$rc" >ma859/qualify.exit.tmp;mv ma859/qualify.exit.tmp ma859/qualify.exit' EXIT
test "$(cat ma858/zstd-control.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma859/tmp"
cp ma858/data/*.parquet ma859/data/
mkdir -p ma859/source/testdata/p7
prefix=zeros3-ed7845dbe22cbea82ff60203d6208f77333a4e24/testdata/p7
a=(); for f in pa_brotli pa_brotli_q6 pa_lz4_raw;do a+=("$prefix/$f.parquet");done
tar --strip-components=3 -xzf df63.tar.gz -C ma859/source/testdata/p7 "${a[@]}"
sha256sum ma859/data/*.parquet ma859/source/testdata/p7/*.parquet >ma859/raw/fixtures.txt
python ma859/clean.py
gofmt -w ma859/source/{zeros3.go,ma859_test.go}
cp ma859/source/zeros3.go ma859/tmp/source-before.go
(cd ma859/source; ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=100s)>ma859/raw/producer-regenerate.log 2>&1
for t in ma859/tmp/source-before.go ma859/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma859/tmp/no-stamp-"$f".go;done
cmp ma859/tmp/no-stamp-tmp.go ma859/tmp/no-stamp-source.go
diff -u --label a/zeros3.go --label b/zeros3.go df63/zeros3.go ma859/source/zeros3.go >ma859/df63-parquet-range-parse-once.patch || test "$?" = 1
cp df63/zeros3.go ma859/reconstruct/
patch --batch --fuzz=0 -s -d ma859/reconstruct -p1 <ma859/df63-parquet-range-parse-once.patch
cmp ma859/reconstruct/zeros3.go ma859/source/zeros3.go
(cd ma859/source;go test -race -short -v -run '^(TestMA859NativeCheckedParquetRanges|TestRepParquetParallelReplayIsExact|TestDF45ProducerIdentity)$' -count=1 -timeout=190s)>ma859/raw/qualify.log 2>&1
(cd ma859/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma859/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma859/zeros3.arm64 zeros3.go)>ma859/raw/build.log 2>&1
sha256sum df63/zeros3.go ma859/source/zeros3.go ma859/zeros3.{amd64,arm64} >ma859/raw/SHA256SUMS
