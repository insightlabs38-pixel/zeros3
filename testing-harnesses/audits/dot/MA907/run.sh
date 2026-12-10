#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma907/qualify.exit ] && [ "$(cat ma907/qualify.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma907/qualify.exit.tmp; mv ma907/qualify.exit.tmp ma907/qualify.exit' EXIT
test "$(cat ma905/run.exit)" = 0
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma907/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma907/source/
for f in testdata testing-harnesses;do
 [ -e ma907/source/"$f" ] || ln -s "../../ma796/qual/$f" ma907/source/"$f"
done
python ma907/clean.py
gofmt -w ma907/source/{zeros3.go,ma907_test.go}
cp ma907/source/zeros3.go ma907/tmp/source-before.go
(cd ma907/source; ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=110s)>ma907/raw/producer-regenerate.log 2>&1
for t in ma907/tmp/source-before.go ma907/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma907/tmp/no-stamp-"$f".go;done
cmp ma907/tmp/no-stamp-tmp.go ma907/tmp/no-stamp-source.go
diff -u --label a/zeros3.go --label b/zeros3.go ma879/pristine/zeros3.go ma907/source/zeros3.go >ma907/df64-carv2-lazy-index.patch || test "$?" = 1
cp ma879/pristine/zeros3.go ma907/reconstruct/zeros3.go
patch --batch --fuzz=0 -s -d ma907/reconstruct -p1 <ma907/df64-carv2-lazy-index.patch
cmp ma907/reconstruct/zeros3.go ma907/source/zeros3.go
(cd ma907/source;go test -race -short -v -run '^(TestMA907NativeCARLazyIndex|TestRepFormatsRoundTrip|TestDF64SpanDescriptor|TestDF45ProducerIdentity)$' -count=1 -timeout=190s)>ma907/raw/qualify.log 2>&1
(cd ma907/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma907/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma907/zeros3.arm64 zeros3.go)>ma907/raw/build.log 2>&1
sha256sum ma879/pristine/zeros3.go ma907/source/zeros3.go ma907/zeros3.{amd64,arm64} >ma907/raw/SHA256SUMS
