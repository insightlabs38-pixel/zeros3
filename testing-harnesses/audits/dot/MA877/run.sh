#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock; flock -w 1200 9
if [ -f ma877/qualify.exit ] && [ "$(cat ma877/qualify.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma877/qualify.exit.tmp; mv ma877/qualify.exit.tmp ma877/qualify.exit' EXIT
test "$(cat ma866/qualify.exit)" = 0; test "$(cat ma873/run.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma877/tmp"
cp df63/go.mod df63/*_test.go ma877/source/
for f in testdata testing-harnesses;do
 [ -e ma877/source/"$f" ] || ln -s "../../ma796/qual/$f" ma877/source/"$f"
done
cp ma866/data/*.sst ma877/data/
cp ma873/data/*.sst ma877/data/
cp ma862/data/rocksdb-zstd.sst ma877/data/
sha256sum ma877/data/*.sst >ma877/raw/fixtures.txt
python ma877/clean.py
python ma877/make-test.py
gofmt -w ma877/source/{zeros3.go,ma877_test.go,ma877_signed_test.go}
cp ma877/source/zeros3.go ma877/tmp/source-before.go
(cd ma877/source; ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=100s)>ma877/raw/producer-regenerate.log 2>&1
for t in ma877/tmp/source-before.go ma877/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma877/tmp/no-stamp-"$f".go;done
cmp ma877/tmp/no-stamp-tmp.go ma877/tmp/no-stamp-source.go
for lane in pristine incremental;do
 base=df63/zeros3.go
 if [ "$lane" = incremental ];then base=ma866/source/zeros3.go;fi
 f=ma877/df63-sst-head-"$lane".patch
 diff -u --label a/zeros3.go --label b/zeros3.go "$base" ma877/source/zeros3.go >"$f" || test "$?" = 1
 cp "$base" ma877/reconstruct/zeros3.go
 patch --batch --fuzz=0 -s -d ma877/reconstruct -p1 <"$f"
 cmp ma877/reconstruct/zeros3.go ma877/source/zeros3.go
done
(cd ma877/source;go test -race -short -v -run '^(TestMA877SignedComposedSSTScope|TestMA877NativeSSTCheckedRanges|TestHardLZ4MatchesPinnedProducerOutput|TestB10SSTKindRanges|TestDF45ProducerIdentity)$' -count=1 -timeout=190s)>ma877/raw/qualify.log 2>&1
(cd ma877/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma877/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma877/zeros3.arm64 zeros3.go)>ma877/raw/build.log 2>&1
sha256sum df63/zeros3.go ma866/source/zeros3.go ma877/source/zeros3.go ma877/zeros3.{amd64,arm64} >ma877/raw/SHA256SUMS
