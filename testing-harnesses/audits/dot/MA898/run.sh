#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma898/qualify.exit ] && [ "$(cat ma898/qualify.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma898/qualify.exit.tmp; mv ma898/qualify.exit.tmp ma898/qualify.exit' EXIT
test "$(cat ma895/raw/holdout-rest.exit)" = 0
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma898/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma898/source/
for f in testdata testing-harnesses;do
 [ -e ma898/source/"$f" ] || ln -s "../../ma796/qual/$f" ma898/source/"$f"
done
cp ma895/data/*.sst ma898/data/
python ma898/make-tests.py
sha256sum ma898/data/*.sst >ma898/raw/fixtures.txt
python ma898/clean.py
gofmt -w ma898/source/{zeros3.go,ma898_test.go,ma898_comparator_test.go}
cp ma898/source/zeros3.go ma898/tmp/source-before.go
(cd ma898/source; ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=110s)>ma898/raw/producer-regenerate.log 2>&1
for t in ma898/tmp/source-before.go ma898/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma898/tmp/no-stamp-"$f".go;done
cmp ma898/tmp/no-stamp-tmp.go ma898/tmp/no-stamp-source.go
diff -u --label a/zeros3.go --label b/zeros3.go ma879/pristine/zeros3.go ma898/source/zeros3.go >ma898/df64-sst-exact-predictor-gate.patch || test "$?" = 1
cp ma879/pristine/zeros3.go ma898/reconstruct/zeros3.go
patch --batch --fuzz=0 -s -d ma898/reconstruct -p1 <ma898/df64-sst-exact-predictor-gate.patch
cmp ma898/reconstruct/zeros3.go ma898/source/zeros3.go
(cd ma898/source;go test -race -short -v -run '^(TestMA898ExactPredictorRejection|TestMA898PredictorWindowTransitions|TestMA898IncumbentSSTRecipeIdentity|TestB10SSTKindRanges|TestDF45ProducerIdentity)$' -count=1 -timeout=220s)>ma898/raw/qualify.log 2>&1
(cd ma898/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma898/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma898/zeros3.arm64 zeros3.go)>ma898/raw/build.log 2>&1
sha256sum ma879/pristine/zeros3.go ma898/source/zeros3.go ma898/zeros3.{amd64,arm64} >ma898/raw/SHA256SUMS
