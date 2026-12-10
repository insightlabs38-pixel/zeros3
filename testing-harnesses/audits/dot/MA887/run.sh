#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma887/qualify.exit ] && [ "$(cat ma887/qualify.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma887/qualify.exit.tmp; mv ma887/qualify.exit.tmp ma887/qualify.exit' EXIT
test "$(cat ma879/qualify.exit)" = 0
test "$(cat ma865/qualify.exit)" = 0
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma887/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma887/source/
cp ma865/source/ma{851,854,859,863,865}_test.go ma887/source/
cp ma879/source/ma877*.go ma887/source/
for f in testdata testing-harnesses;do
 [ -e ma887/source/"$f" ] || ln -s "../../ma796/qual/$f" ma887/source/"$f"
done
cp ma865/data/*.parquet ma879/data/*.sst ma887/data/
sha256sum ma887/data/* >ma887/raw/fixtures.txt
bash ma887/restore-git-fixture.sh
python ma887/compose.py >ma887/raw/compose.log 2>&1
gofmt -w ma887/source/zeros3.go
cp ma887/source/zeros3.go ma887/tmp/source-before.go
(cd ma887/source; ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=110s)>ma887/raw/producer-regenerate.log 2>&1
for t in ma887/tmp/source-before.go ma887/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma887/tmp/no-stamp-"$f".go;done
cmp ma887/tmp/no-stamp-tmp.go ma887/tmp/no-stamp-source.go
diff -u --label a/zeros3.go --label b/zeros3.go ma879/pristine/zeros3.go ma887/source/zeros3.go >ma887/df64-range-portfolio.patch || test "$?" = 1
cp ma879/pristine/zeros3.go ma887/reconstruct/zeros3.go
patch --batch --fuzz=0 -s -d ma887/reconstruct -p1 <ma887/df64-range-portfolio.patch
cmp ma887/reconstruct/zeros3.go ma887/source/zeros3.go
(cd ma887/source;go test -race -short -v -run '^(TestMA851ExactStreamWidthAndFailureBoundaries|TestMA854OnlyShortNativeRangesGetAStreamHint|TestMA859NativeCheckedParquetRanges|TestMA863ParquetLeafIdentityAndReclaim|TestMA865SignedComposedParquetScope|TestMA877SignedComposedSSTScope|TestMA877NativeSSTCheckedRanges|TestB10SSTKindRanges|TestDF64SpanDescriptor|TestDF64HandlesBounded|TestDF45ProducerIdentity)$' -count=1 -timeout=230s)>ma887/raw/qualify.log 2>&1
(cd ma887/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma887/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma887/zeros3.arm64 zeros3.go)>ma887/raw/build.log 2>&1
sha256sum ma879/pristine/zeros3.go ma887/source/zeros3.go ma887/zeros3.{amd64,arm64} >ma887/raw/SHA256SUMS
