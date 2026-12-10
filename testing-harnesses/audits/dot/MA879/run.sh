#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock; flock -w 1200 9
if [ -f ma879/qualify.exit ] && [ "$(cat ma879/qualify.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma879/qualify.exit.tmp; mv ma879/qualify.exit.tmp ma879/qualify.exit' EXIT
test "$(cat ma866/qualify.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma879/tmp"
bash ma879/acquire.sh
cp ma879/pristine/go.mod ma879/pristine/*_test.go ma879/source/
for f in testdata testing-harnesses;do
 [ -e ma879/source/"$f" ] || ln -s "../../ma796/qual/$f" ma879/source/"$f"
done
cp ma866/data/*.sst ma873/data/*.sst ma862/data/rocksdb-zstd.sst ma879/data/
sha256sum ma879/data/*.sst >ma879/raw/fixtures.txt
python ma879/prepare.py >ma879/raw/prepare.log 2>&1
gofmt -w ma879/source/zeros3.go
cp ma879/source/zeros3.go ma879/tmp/source-before.go
(cd ma879/source; ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=110s)>ma879/raw/producer-regenerate.log 2>&1
for t in ma879/tmp/source-before.go ma879/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma879/tmp/no-stamp-"$f".go;done
cmp ma879/tmp/no-stamp-tmp.go ma879/tmp/no-stamp-source.go
diff -u --label a/zeros3.go --label b/zeros3.go ma879/pristine/zeros3.go ma879/source/zeros3.go >ma879/df64-sst-range-verified.patch || test "$?" = 1
cp ma879/pristine/zeros3.go ma879/reconstruct/
patch --batch --fuzz=0 -s -d ma879/reconstruct -p1 <ma879/df64-sst-range-verified.patch
cmp ma879/reconstruct/zeros3.go ma879/source/zeros3.go
(cd ma879/source;go test -race -short -v -run '^(TestMA877SignedComposedSSTScope|TestMA877NativeSSTCheckedRanges|TestMA879SignedComposedSSTScope|TestMA866NativeSSTCheckedRanges|TestB10SSTKindRanges|TestDF64SpanDescriptor|TestDF64HandlesBounded|TestDF45ProducerIdentity)$' -count=1 -timeout=220s)>ma879/raw/qualify.log 2>&1
(cd ma879/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma879/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma879/zeros3.arm64 zeros3.go)>ma879/raw/build.log 2>&1
sha256sum ma879/pristine/zeros3.go ma879/source/zeros3.go ma879/zeros3.{amd64,arm64} >ma879/raw/SHA256SUMS
