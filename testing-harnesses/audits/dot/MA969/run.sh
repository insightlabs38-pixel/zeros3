#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma969/qualify.exit ] && [ "$(cat ma969/qualify.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma969/qualify.exit.tmp; mv ma969/qualify.exit.tmp ma969/qualify.exit' EXIT
test "$(cat ma966/run.exit)" = 0
cat <<'HASHES' | sha256sum -c >ma969/raw/input-pins.txt
56efa60f3b46f3aac3698ae359bf57fd4cd57df5972650c1d304584f34f36310  ma849/archives/curl-8_17_0.tar.gz
b9caf1f5f603cef278ecec41e5f83bc577985ac3638ed1cd5dd9acfd88b4882a  ma849/archives/release-1.29.4.tar.gz
HASHES
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma969/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma969/source/
[ -e ma969/source/testdata ] || ln -s ../../ma796/qual/testdata ma969/source/testdata
[ -e ma969/source/testing-harnesses ] || ln -s ../../ma820/source/testing-harnesses ma969/source/testing-harnesses
python ma969/clean.py
gofmt -w ma969/source/{zeros3.go,ma969_test.go}
cp ma969/source/zeros3.go ma969/tmp/source-before.go
(cd ma969/source; ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=110s)>ma969/raw/producer-regenerate.log 2>&1
for t in ma969/tmp/source-before.go ma969/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma969/tmp/no-stamp-"$f".go;done
cmp ma969/tmp/no-stamp-tmp.go ma969/tmp/no-stamp-source.go
diff -u --label a/zeros3.go --label b/zeros3.go ma879/pristine/zeros3.go ma969/source/zeros3.go >ma969/df64-zip-stored-cap-and-direct.patch || test "$?" = 1
cp ma879/pristine/zeros3.go ma969/reconstruct/zeros3.go
patch --batch --fuzz=0 -s -d ma969/reconstruct -p1 <ma969/df64-zip-stored-cap-and-direct.patch
cmp ma969/reconstruct/zeros3.go ma969/source/zeros3.go
(cd ma969/source;go test -race -short -v -run '^(TestMA969StoredRange|TestDF64SpanDescriptor|TestDF45ProducerIdentity)$' -count=1 -timeout=190s)>ma969/raw/qualify.log 2>&1
(cd ma969/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma969/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma969/zeros3.arm64 zeros3.go)>ma969/raw/build.log 2>&1
sha256sum ma879/pristine/zeros3.go ma969/source/zeros3.go ma969/zeros3.{amd64,arm64} >ma969/raw/SHA256SUMS
