#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma973/qualify.exit ] && [ "$(cat ma973/qualify.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma973/qualify.exit.tmp; mv ma973/qualify.exit.tmp ma973/qualify.exit' EXIT
for a in ma960 ma962 ma965 ma969;do test "$(cat "$a/qualify.exit")" = 0;done
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
cat <<'HASHES' | sha256sum -c >ma973/raw/input-pins.txt
3d531799d2cf2cac8e294ec6e3229e07bfca60dc6c783fe69e7712738bef7283  ma808/inputs/git.tar.gz
56efa60f3b46f3aac3698ae359bf57fd4cd57df5972650c1d304584f34f36310  ma849/archives/curl-8_17_0.tar.gz
b9caf1f5f603cef278ecec41e5f83bc577985ac3638ed1cd5dd9acfd88b4882a  ma849/archives/release-1.29.4.tar.gz
fce60dc771129b50010a91efc575657550a83ce6b81eb4a77c4ebd0af44582c3  ma849/archives/curl-8_15_0.tar.gz
44f02d3567506623bf8d2032ddbc32671e4e4f830f1a4f5ad26a2cc92b1e2017  ma849/archives/release-1.26.3.tar.gz
HASHES
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma973/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma973/source/
[ -e ma973/source/testdata ] || ln -s ../../ma796/qual/testdata ma973/source/testdata
[ -e ma973/source/testing-harnesses ] || ln -s ../../ma820/source/testing-harnesses ma973/source/testing-harnesses
if ! [ -s ma973/df64-zip-optional-stack.patch ];then
 python3 ma973/compose.py
 gofmt -w ma973/source/{zeros3.go,ma973_test.go}
 cp ma973/source/zeros3.go ma973/tmp/source-before.go
 (cd ma973/source;ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=120s)>ma973/raw/producer-regenerate.log 2>&1
 for t in ma973/tmp/source-before.go ma973/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma973/tmp/no-stamp-"$f".go;done
 cmp ma973/tmp/no-stamp-tmp.go ma973/tmp/no-stamp-source.go
 diff -u --label a/zeros3.go --label b/zeros3.go ma879/pristine/zeros3.go ma973/source/zeros3.go >ma973/df64-zip-optional-stack.patch.pending || test "$?" = 1
 mv ma973/df64-zip-optional-stack.patch.pending ma973/df64-zip-optional-stack.patch
fi
cp ma879/pristine/zeros3.go ma973/reconstruct/zeros3.go
patch --batch --fuzz=0 -s -d ma973/reconstruct -p1 <ma973/df64-zip-optional-stack.patch
cmp ma973/reconstruct/zeros3.go ma973/source/zeros3.go
for group in ranges budget compatibility;do
 [ ! -e "ma973/raw/$group.ready" ] || continue
 case "$group" in
 ranges) regex='^(TestMA962ZipParallel|TestMA965ZipFrontClip|TestMA969StoredRange)$';;
 budget) regex='^TestMA973ZipRetainedBudget$';;
 compatibility) regex='^(TestDF64SpanDescriptor|TestDF45ProducerIdentity)$';;
 esac
 (cd ma973/source;go test -race -short -v -run "$regex" -count=1 -timeout=180s)>"ma973/raw/$group.log" 2>&1
 sha256sum "ma973/raw/$group.log" >"ma973/raw/$group.ready.pending"
 mv "ma973/raw/$group.ready.pending" "ma973/raw/$group.ready"
done
(cd ma973/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma973/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma973/zeros3.arm64 zeros3.go)>ma973/raw/build.log 2>&1
sha256sum ma879/pristine/zeros3.go ma973/source/zeros3.go ma973/zeros3.{amd64,arm64} >ma973/raw/SHA256SUMS
