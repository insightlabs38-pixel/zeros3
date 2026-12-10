#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma919/qualify.exit ] && [ "$(cat ma919/qualify.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma919/qualify.exit.tmp; mv ma919/qualify.exit.tmp ma919/qualify.exit' EXIT
test "$(cat ma914/run.exit)" = 0
cat <<'HASHES' | sha256sum -c >ma919/raw/input-pins.txt
fce60dc771129b50010a91efc575657550a83ce6b81eb4a77c4ebd0af44582c3  ma849/archives/curl-8_15_0.tar.gz
0eada60cd74e19eda887d822c8f6f2e22b18e4babbe0b2856b9210bb7067e1b4  ma849/archives/release-1.28.0.tar.gz
HASHES
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma919/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma919/source/
for f in testdata testing-harnesses;do
 [ -e ma919/source/"$f" ] || ln -s "../../ma796/qual/$f" ma919/source/"$f"
done
python ma919/clean.py
gofmt -w ma919/source/{zeros3.go,ma919_test.go}
cp ma919/source/zeros3.go ma919/tmp/source-before.go
(cd ma919/source; ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=110s)>ma919/raw/producer-regenerate.log 2>&1
for t in ma919/tmp/source-before.go ma919/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma919/tmp/no-stamp-"$f".go;done
cmp ma919/tmp/no-stamp-tmp.go ma919/tmp/no-stamp-source.go
diff -u --label a/zeros3.go --label b/zeros3.go ma879/pristine/zeros3.go ma919/source/zeros3.go >ma919/df64-car-parse-capacity.patch || test "$?" = 1
cp ma879/pristine/zeros3.go ma919/reconstruct/zeros3.go
patch --batch --fuzz=0 -s -d ma919/reconstruct -p1 <ma919/df64-car-parse-capacity.patch
cmp ma919/reconstruct/zeros3.go ma919/source/zeros3.go
(cd ma919/source;go test -race -short -v -run '^(TestMA919NativeCARCapHints|TestRepKindMatrixRoundTrip|TestDF64SpanDescriptor|TestDF45ProducerIdentity)$' -count=1 -timeout=190s)>ma919/raw/qualify.log 2>&1
(cd ma919/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma919/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma919/zeros3.arm64 zeros3.go)>ma919/raw/build.log 2>&1
sha256sum ma879/pristine/zeros3.go ma919/source/zeros3.go ma919/zeros3.{amd64,arm64} >ma919/raw/SHA256SUMS
