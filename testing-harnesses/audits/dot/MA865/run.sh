#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 1200 9
if [ -f ma865/qualify.exit ] && [ "$(cat ma865/qualify.exit)" = 0 ];then exit 0;fi
trap 'rc=$?;printf "%s\n" "$rc" >ma865/qualify.exit.tmp;mv ma865/qualify.exit.tmp ma865/qualify.exit' EXIT
test "$(cat ma863/qualify.exit)" = 0
test "$(cat ma854/qualify.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma865/tmp"
cp ma858/data/*.parquet ma865/data/
mkdir -p ma865/source/testdata/p7
prefix=zeros3-ed7845dbe22cbea82ff60203d6208f77333a4e24/testdata/p7
a=(); for f in pa_brotli pa_brotli_q6 pa_lz4_raw;do a+=("$prefix/$f.parquet");done
tar --unlink-first --strip-components=3 -xzf df63.tar.gz -C ma865/source/testdata/p7 "${a[@]}"
sha256sum ma865/data/*.parquet ma865/source/testdata/p7/*.parquet >ma865/raw/fixtures.txt
python ma865/compose.py >ma865/raw/compose.log 2>&1
gofmt -w ma865/source/{zeros3.go,ma865_test.go}
cp ma865/source/zeros3.go ma865/tmp/source-before.go
(cd ma865/source; ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=100s)>ma865/raw/producer-regenerate.log 2>&1
for t in ma865/tmp/source-before.go ma865/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma865/tmp/no-stamp-"$f".go;done
cmp ma865/tmp/no-stamp-tmp.go ma865/tmp/no-stamp-source.go
diff -u --label a/zeros3.go --label b/zeros3.go df63/zeros3.go ma865/source/zeros3.go >ma865/df63-short-and-parquet-verified.patch || test "$?" = 1
cp df63/zeros3.go ma865/reconstruct/
patch --batch --fuzz=0 -s -d ma865/reconstruct -p1 <ma865/df63-short-and-parquet-verified.patch
cmp ma865/reconstruct/zeros3.go ma865/source/zeros3.go
(cd ma865/source;go test -race -short -v -run '^(TestMA865SignedComposedParquetScope|TestMA863ParquetLeafIdentityAndReclaim|TestMA854OnlyShortNativeRangesGetAStreamHint|TestMA851ExactStreamWidthAndFailureBoundaries|TestMA859NativeCheckedParquetRanges|TestRepParquetParallelReplayIsExact|TestDF45ProducerIdentity)$' -count=1 -timeout=190s)>ma865/raw/qualify.log 2>&1
(cd ma865/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma865/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma865/zeros3.arm64 zeros3.go)>ma865/raw/build.log 2>&1
sha256sum df63/zeros3.go ma854/source/zeros3.go ma863/source/zeros3.go ma865/source/zeros3.go ma865/zeros3.{amd64,arm64} >ma865/raw/SHA256SUMS
