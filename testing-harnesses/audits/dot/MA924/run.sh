#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma924/qualify.exit ] && [ "$(cat ma924/qualify.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma924/qualify.exit.tmp; mv ma924/qualify.exit.tmp ma924/qualify.exit' EXIT
test "$(cat ma920/run.exit)" = 0
cat <<'HASHES' | sha256sum -c >ma924/raw/input-pins.txt
56efa60f3b46f3aac3698ae359bf57fd4cd57df5972650c1d304584f34f36310  ma849/archives/curl-8_17_0.tar.gz
b9caf1f5f603cef278ecec41e5f83bc577985ac3638ed1cd5dd9acfd88b4882a  ma849/archives/release-1.29.4.tar.gz
HASHES
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma924/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma924/source/
for f in testdata testing-harnesses;do
 [ -e ma924/source/"$f" ] || ln -s "../../ma796/qual/$f" ma924/source/"$f"
done
python ma924/clean.py
gofmt -w ma924/source/{zeros3.go,ma924_test.go}
cp ma924/source/zeros3.go ma924/tmp/source-before.go
(cd ma924/source; ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=110s)>ma924/raw/producer-regenerate.log 2>&1
for t in ma924/tmp/source-before.go ma924/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma924/tmp/no-stamp-"$f".go;done
cmp ma924/tmp/no-stamp-tmp.go ma924/tmp/no-stamp-source.go
diff -u --label a/zeros3.go --label b/zeros3.go ma879/pristine/zeros3.go ma924/source/zeros3.go >ma924/df64-car-assembly-capacity.patch || test "$?" = 1
cp ma879/pristine/zeros3.go ma924/reconstruct/zeros3.go
patch --batch --fuzz=0 -s -d ma924/reconstruct -p1 <ma924/df64-car-assembly-capacity.patch
cmp ma924/reconstruct/zeros3.go ma924/source/zeros3.go
(cd ma924/source;go test -race -short -v -run '^(TestMA924NativeCARAssembly|TestRepKindMatrixRoundTrip|TestDF64SpanDescriptor|TestDF45ProducerIdentity)$' -count=1 -timeout=190s)>ma924/raw/qualify.log 2>&1
(cd ma924/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma924/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma924/zeros3.arm64 zeros3.go)>ma924/raw/build.log 2>&1
sha256sum ma879/pristine/zeros3.go ma924/source/zeros3.go ma924/zeros3.{amd64,arm64} >ma924/raw/SHA256SUMS
