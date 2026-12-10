#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma892/qualify.exit ] && [ "$(cat ma892/qualify.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma892/qualify.exit.tmp; mv ma892/qualify.exit.tmp ma892/qualify.exit' EXIT
test "$(cat ma889/run.exit)" = 0
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma892/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma892/source/
for f in testdata testing-harnesses;do
 [ -e ma892/source/"$f" ] || ln -s "../../ma796/qual/$f" ma892/source/"$f"
done
cp ma886/data/*.sst ma892/data/
sha256sum ma892/data/*.sst >ma892/raw/fixtures.txt
python ma892/clean.py
gofmt -w ma892/source/{zeros3.go,ma892_test.go}
cp ma892/source/zeros3.go ma892/tmp/source-before.go
(cd ma892/source; ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=110s)>ma892/raw/producer-regenerate.log 2>&1
for t in ma892/tmp/source-before.go ma892/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma892/tmp/no-stamp-"$f".go;done
cmp ma892/tmp/no-stamp-tmp.go ma892/tmp/no-stamp-source.go
diff -u --label a/zeros3.go --label b/zeros3.go ma879/pristine/zeros3.go ma892/source/zeros3.go >ma892/df64-sst-predictor-scratch.patch || test "$?" = 1
cp ma879/pristine/zeros3.go ma892/reconstruct/zeros3.go
patch --batch --fuzz=0 -s -d ma892/reconstruct -p1 <ma892/df64-sst-predictor-scratch.patch
cmp ma892/reconstruct/zeros3.go ma892/source/zeros3.go
(cd ma892/source;go test -race -short -v -run '^(TestMA892ExactScratchPredictorBoundaries|TestMA892NativePredictorIDs|TestB10SSTKindRanges|TestDF45ProducerIdentity)$' -count=1 -timeout=190s)>ma892/raw/qualify.log 2>&1
(cd ma892/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma892/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma892/zeros3.arm64 zeros3.go)>ma892/raw/build.log 2>&1
sha256sum ma879/pristine/zeros3.go ma892/source/zeros3.go ma892/zeros3.{amd64,arm64} >ma892/raw/SHA256SUMS
