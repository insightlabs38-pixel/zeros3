#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma962/qualify.exit ] && [ "$(cat ma962/qualify.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma962/qualify.exit.tmp; mv ma962/qualify.exit.tmp ma962/qualify.exit' EXIT
test "$(cat ma957/run.exit)" = 0
cat <<'HASHES' | sha256sum -c >ma962/raw/input-pins.txt
fce60dc771129b50010a91efc575657550a83ce6b81eb4a77c4ebd0af44582c3  ma849/archives/curl-8_15_0.tar.gz
44f02d3567506623bf8d2032ddbc32671e4e4f830f1a4f5ad26a2cc92b1e2017  ma849/archives/release-1.26.3.tar.gz
HASHES
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma962/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma962/source/
[ -e ma962/source/testdata ] || ln -s ../../ma796/qual/testdata ma962/source/testdata
[ -e ma962/source/testing-harnesses ] || ln -s ../../ma820/source/testing-harnesses ma962/source/testing-harnesses
python ma962/clean.py
gofmt -w ma962/source/{zeros3.go,ma962_test.go}
cp ma962/source/zeros3.go ma962/tmp/source-before.go
(cd ma962/source; ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=110s)>ma962/raw/producer-regenerate.log 2>&1
for t in ma962/tmp/source-before.go ma962/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma962/tmp/no-stamp-"$f".go;done
cmp ma962/tmp/no-stamp-tmp.go ma962/tmp/no-stamp-source.go
diff -u --label a/zeros3.go --label b/zeros3.go ma879/pristine/zeros3.go ma962/source/zeros3.go >ma962/df64-zip-stored-worker-gate.patch || test "$?" = 1
cp ma879/pristine/zeros3.go ma962/reconstruct/zeros3.go
patch --batch --fuzz=0 -s -d ma962/reconstruct -p1 <ma962/df64-zip-stored-worker-gate.patch
cmp ma962/reconstruct/zeros3.go ma962/source/zeros3.go
(cd ma962/source;go test -race -short -v -run '^(TestMA962ZipParallel|TestDF64SpanDescriptor|TestDF45ProducerIdentity)$' -count=1 -timeout=190s)>ma962/raw/qualify.log 2>&1
(cd ma962/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma962/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma962/zeros3.arm64 zeros3.go)>ma962/raw/build.log 2>&1
sha256sum ma879/pristine/zeros3.go ma962/source/zeros3.go ma962/zeros3.{amd64,arm64} >ma962/raw/SHA256SUMS
