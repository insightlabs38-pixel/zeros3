#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 1200 9
if [ -f ma866/qualify.exit ] && [ "$(cat ma866/qualify.exit)" = 0 ];then exit 0;fi
trap 'rc=$?;printf "%s\n" "$rc" >ma866/qualify.exit.tmp;mv ma866/qualify.exit.tmp ma866/qualify.exit' EXIT
test "$(cat ma864/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma866/tmp"
cp ma864/data/*.sst ma866/data/
mkdir -p ma866/source/testdata/p7 ma866/source/testing-harnesses/z3/sstz3/testdata
tar --strip-components=3 -xzf df63.tar.gz -C ma866/source/testdata/p7 zeros3-ed7845dbe22cbea82ff60203d6208f77333a4e24/testdata/p7/rocksdb_lz4_small.sst
cp ma862/data/rocksdb-zstd.sst ma866/source/testing-harnesses/z3/sstz3/testdata/
sha256sum ma866/data/*.sst ma866/source/testdata/p7/*.sst ma866/source/testing-harnesses/z3/sstz3/testdata/*.sst >ma866/raw/fixtures.txt
python ma866/clean.py
gofmt -w ma866/source/{zeros3.go,ma866_test.go}
cp ma866/source/zeros3.go ma866/tmp/source-before.go
(cd ma866/source; ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=100s)>ma866/raw/producer-regenerate.log 2>&1
for t in ma866/tmp/source-before.go ma866/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma866/tmp/no-stamp-"$f".go;done
cmp ma866/tmp/no-stamp-tmp.go ma866/tmp/no-stamp-source.go
diff -u --label a/zeros3.go --label b/zeros3.go df63/zeros3.go ma866/source/zeros3.go >ma866/df63-sst-range-parse-once.patch || test "$?" = 1
cp df63/zeros3.go ma866/reconstruct/
patch --batch --fuzz=0 -s -d ma866/reconstruct -p1 <ma866/df63-sst-range-parse-once.patch
cmp ma866/reconstruct/zeros3.go ma866/source/zeros3.go
(cd ma866/source;go test -race -short -v -run '^(TestMA866NativeSSTCheckedRanges|TestB10SSTKindRanges|TestDF45ProducerIdentity)$' -count=1 -timeout=190s)>ma866/raw/qualify.log 2>&1
(cd ma866/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma866/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma866/zeros3.arm64 zeros3.go)>ma866/raw/build.log 2>&1
sha256sum df63/zeros3.go ma866/source/zeros3.go ma866/zeros3.{amd64,arm64} >ma866/raw/SHA256SUMS
