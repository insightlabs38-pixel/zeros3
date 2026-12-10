#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock; flock -w 1200 9
if [ -f ma870/qualify.exit ] && [ "$(cat ma870/qualify.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma870/qualify.exit.tmp; mv ma870/qualify.exit.tmp ma870/qualify.exit' EXIT
test "$(cat ma799/run.exit)" = 0; test "$(cat ma866/qualify.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma870/tmp"
cp df63/go.mod df63/*_test.go ma796/qual/ma{793,796}_qual_test.go ma866/source/ma866_test.go ma870/source/
for f in testdata testing-harnesses;do
 [ -e ma870/source/"$f" ] || ln -s "../../ma796/qual/$f" ma870/source/"$f"
done
cp ma866/data/*.sst ma870/data/
cp ma862/data/rocksdb-zstd.sst ma870/data/
sha256sum ma870/data/*.sst >ma870/raw/fixtures.txt
python ma870/compose.py >ma870/raw/compose.log
gofmt -w ma870/source/{zeros3.go,ma870_test.go}
cp ma870/source/zeros3.go ma870/tmp/source-before.go
(cd ma870/source; ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=100s)>ma870/raw/producer-regenerate.log 2>&1
for t in ma870/tmp/source-before.go ma870/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma870/tmp/no-stamp-"$f".go;done
cmp ma870/tmp/no-stamp-tmp.go ma870/tmp/no-stamp-source.go
diff -u --label a/zeros3.go --label b/zeros3.go df63/zeros3.go ma870/source/zeros3.go >ma870/df63-sst-payload-and-range.patch || test "$?" = 1
cp df63/zeros3.go ma870/reconstruct/
patch --batch --fuzz=0 -s -d ma870/reconstruct -p1 <ma870/df63-sst-payload-and-range.patch
cmp ma870/reconstruct/zeros3.go ma870/source/zeros3.go
(cd ma870/source;go test -race -short -v -run '^(TestMA870SignedComposedSSTScope|TestMA866NativeSSTCheckedRanges|TestMA796HistoryHintPreservesNeededStorage|TestMA793NativeSSTZstdScratch|TestHardLZ4MatchesPinnedProducerOutput|TestB10SSTKindRanges|TestRepParquetParallelReplayIsExact|TestDF45ProducerIdentity)$' -count=1 -timeout=190s)>ma870/raw/qualify.log 2>&1
(cd ma870/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma870/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma870/zeros3.arm64 zeros3.go)>ma870/raw/build.log 2>&1
sha256sum df63/zeros3.go ma796/qual/zeros3.go ma866/source/zeros3.go ma870/source/zeros3.go ma870/zeros3.{amd64,arm64} >ma870/raw/SHA256SUMS
