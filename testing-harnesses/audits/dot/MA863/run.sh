#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 1200 9
if [ -f ma863/qualify.exit ] && [ "$(cat ma863/qualify.exit)" = 0 ];then exit 0;fi
trap 'rc=$?;printf "%s\n" "$rc" >ma863/qualify.exit.tmp;mv ma863/qualify.exit.tmp ma863/qualify.exit' EXIT
test "$(cat ma860/run.exit)" = 0
test "$(cat ma859/qualify.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma863/tmp"
cp ma858/data/*.parquet ma863/data/
mkdir -p ma863/source/testdata/p7
prefix=zeros3-ed7845dbe22cbea82ff60203d6208f77333a4e24/testdata/p7
a=(); for f in pa_brotli pa_brotli_q6 pa_lz4_raw;do a+=("$prefix/$f.parquet");done
tar --unlink-first --strip-components=3 -xzf df63.tar.gz -C ma863/source/testdata/p7 "${a[@]}"
sha256sum ma863/data/*.parquet ma863/source/testdata/p7/*.parquet >ma863/raw/fixtures.txt
python ma863/clean.py
gofmt -w ma863/source/{zeros3.go,ma863_test.go}
cp ma863/source/zeros3.go ma863/tmp/source-before.go
(cd ma863/source; ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=100s)>ma863/raw/producer-regenerate.log 2>&1
for t in ma863/tmp/source-before.go ma863/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma863/tmp/no-stamp-"$f".go;done
cmp ma863/tmp/no-stamp-tmp.go ma863/tmp/no-stamp-source.go
diff -u --label a/zeros3.go --label b/zeros3.go df63/zeros3.go ma863/source/zeros3.go >ma863/df63-parquet-range-and-expansion.patch || test "$?" = 1
diff -u --label a/zeros3.go --label b/zeros3.go ma859/source/zeros3.go ma863/source/zeros3.go >ma863/parquet-leaf-expansion-after-ma859.patch || test "$?" = 1
cp ma859/source/zeros3.go ma863/reconstruct/
patch --batch --fuzz=0 -s -d ma863/reconstruct -p1 <ma863/parquet-leaf-expansion-after-ma859.patch
cmp ma863/reconstruct/zeros3.go ma863/source/zeros3.go
cp df63/zeros3.go ma863/reconstruct/
patch --batch --fuzz=0 -s -d ma863/reconstruct -p1 <ma863/df63-parquet-range-and-expansion.patch
cmp ma863/reconstruct/zeros3.go ma863/source/zeros3.go
(cd ma863/source;go test -race -short -v -run '^(TestMA863ParquetLeafIdentityAndReclaim|TestMA859NativeCheckedParquetRanges|TestRepParquetParallelReplayIsExact|TestDF45ProducerIdentity)$' -count=1 -timeout=190s)>ma863/raw/qualify.log 2>&1
(cd ma863/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma863/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma863/zeros3.arm64 zeros3.go)>ma863/raw/build.log 2>&1
sha256sum df63/zeros3.go ma859/source/zeros3.go ma863/source/zeros3.go ma863/zeros3.{amd64,arm64} >ma863/raw/SHA256SUMS
