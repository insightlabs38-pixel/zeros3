#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma949/qualify.exit ] && [ "$(cat ma949/qualify.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma949/qualify.exit.tmp; mv ma949/qualify.exit.tmp ma949/qualify.exit' EXIT
test "$(cat ma945/run.exit)" = 0
cat <<'HASHES' | sha256sum -c >ma949/raw/input-pins.txt
fce60dc771129b50010a91efc575657550a83ce6b81eb4a77c4ebd0af44582c3  ma849/archives/curl-8_15_0.tar.gz
44f02d3567506623bf8d2032ddbc32671e4e4f830f1a4f5ad26a2cc92b1e2017  ma849/archives/release-1.26.3.tar.gz
HASHES
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma949/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma949/source/
[ -e ma949/source/testdata ] || ln -s ../../ma796/qual/testdata ma949/source/testdata
[ -e ma949/source/testing-harnesses ] || ln -s ../../ma820/source/testing-harnesses ma949/source/testing-harnesses
python ma949/clean.py
gofmt -w ma949/source/{zeros3.go,ma949_test.go}
cp ma949/source/zeros3.go ma949/tmp/source-before.go
(cd ma949/source; ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=110s)>ma949/raw/producer-regenerate.log 2>&1
for t in ma949/tmp/source-before.go ma949/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma949/tmp/no-stamp-"$f".go;done
cmp ma949/tmp/no-stamp-tmp.go ma949/tmp/no-stamp-source.go
diff -u --label a/zeros3.go --label b/zeros3.go ma879/pristine/zeros3.go ma949/source/zeros3.go >ma949/df64-zip-stored-range-cap.patch || test "$?" = 1
cp ma879/pristine/zeros3.go ma949/reconstruct/zeros3.go
patch --batch --fuzz=0 -s -d ma949/reconstruct -p1 <ma949/df64-zip-stored-range-cap.patch
cmp ma949/reconstruct/zeros3.go ma949/source/zeros3.go
(cd ma949/source;go test -race -short -v -run '^(TestMA949StoredRange|TestDF64SpanDescriptor|TestDF45ProducerIdentity)$' -count=1 -timeout=190s)>ma949/raw/qualify.log 2>&1
(cd ma949/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma949/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma949/zeros3.arm64 zeros3.go)>ma949/raw/build.log 2>&1
sha256sum ma879/pristine/zeros3.go ma949/source/zeros3.go ma949/zeros3.{amd64,arm64} >ma949/raw/SHA256SUMS
