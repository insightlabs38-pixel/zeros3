#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma909/qualify.exit ] && [ "$(cat ma909/qualify.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma909/qualify.exit.tmp; mv ma909/qualify.exit.tmp ma909/qualify.exit' EXIT
test "$(cat ma906/run.exit)" = 0
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma909/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma909/source/
for f in testdata testing-harnesses;do
 [ -e ma909/source/"$f" ] || ln -s "../../ma796/qual/$f" ma909/source/"$f"
done
python ma909/clean.py
gofmt -w ma909/source/{zeros3.go,ma909_test.go,ma909_oracle_test.go}
cp ma909/source/zeros3.go ma909/tmp/source-before.go
(cd ma909/source; ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=110s)>ma909/raw/producer-regenerate.log 2>&1
for t in ma909/tmp/source-before.go ma909/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma909/tmp/no-stamp-"$f".go;done
cmp ma909/tmp/no-stamp-tmp.go ma909/tmp/no-stamp-source.go
diff -u --label a/zeros3.go --label b/zeros3.go ma879/pristine/zeros3.go ma909/source/zeros3.go >ma909/df64-carv2-owned-index.patch || test "$?" = 1
cp ma879/pristine/zeros3.go ma909/reconstruct/zeros3.go
patch --batch --fuzz=0 -s -d ma909/reconstruct -p1 <ma909/df64-carv2-owned-index.patch
cmp ma909/reconstruct/zeros3.go ma909/source/zeros3.go
(cd ma909/source;go test -race -short -v -run '^(TestMA909NativeCAROwnedIndex|TestRepKindMatrixRoundTrip|TestDF64SpanDescriptor|TestDF45ProducerIdentity)$' -count=1 -timeout=190s)>ma909/raw/qualify.log 2>&1
(cd ma909/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma909/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma909/zeros3.arm64 zeros3.go)>ma909/raw/build.log 2>&1
sha256sum ma879/pristine/zeros3.go ma909/source/zeros3.go ma909/zeros3.{amd64,arm64} >ma909/raw/SHA256SUMS
