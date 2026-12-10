#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma931/qualify.exit ] && [ "$(cat ma931/qualify.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma931/qualify.exit.tmp; mv ma931/qualify.exit.tmp ma931/qualify.exit' EXIT
test "$(cat ma926/run.exit)" = 0
cat <<'HASHES' | sha256sum -c >ma931/raw/input-pins.txt
f6b82b73e9eb691ab1b47f958e4f9d3595ca97c96a86ca7aed2a0b4555df3e6c  ma820/source/testing-harnesses/z3/gitz3/testdata/git-ofs.pack
1cfc73857445f997b448e64c31fb53967d7df51594a9d5c80de039ac3fe06d11  ma820/source/testing-harnesses/z3/gitz3/testdata/git-ref.pack
54e064a51246923db846e850af800cac4a51c1278d9fcc425aae3c7023163925  ma820/source/testing-harnesses/z3/gitz3/testdata/libarchive-ofs.pack
d3209c993f3a9d4949593bf4dcfed68e18533153fc4cfff353e59e528089f6d5  ma820/source/testing-harnesses/z3/gitz3/testdata/libarchive-ref.pack
56efa60f3b46f3aac3698ae359bf57fd4cd57df5972650c1d304584f34f36310  ma849/archives/curl-8_17_0.tar.gz
7268b12d25a41cbea2e7fd7daccd9f9d84638c4a8fa5e56faa126e0db055b035  ma820/source/testing-harnesses/testdata/i1c-git/lab-git.json
HASHES
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma931/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma931/source/
[ -e ma931/source/testdata ] || ln -s ../../ma796/qual/testdata ma931/source/testdata
[ -e ma931/source/testing-harnesses ] || ln -s ../../ma820/source/testing-harnesses ma931/source/testing-harnesses
python ma931/clean.py
gofmt -w ma931/source/{zeros3.go,ma931_test.go}
cp ma931/source/zeros3.go ma931/tmp/source-before.go
(cd ma931/source; ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=110s)>ma931/raw/producer-regenerate.log 2>&1
for t in ma931/tmp/source-before.go ma931/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma931/tmp/no-stamp-"$f".go;done
cmp ma931/tmp/no-stamp-tmp.go ma931/tmp/no-stamp-source.go
diff -u --label a/zeros3.go --label b/zeros3.go ma879/pristine/zeros3.go ma931/source/zeros3.go >ma931/df64-git-native-replay.patch || test "$?" = 1
cp ma879/pristine/zeros3.go ma931/reconstruct/zeros3.go
patch --batch --fuzz=0 -s -d ma931/reconstruct -p1 <ma931/df64-git-native-replay.patch
cmp ma931/reconstruct/zeros3.go ma931/source/zeros3.go
(cd ma931/source;go test -race -short -v -run '^(TestMA931GitWholeNative|TestMA931ValidMultiPieceReplay|TestRepGitLabWireAndReaderAt|TestDF64SpanDescriptor|TestDF45ProducerIdentity)$' -count=1 -timeout=190s)>ma931/raw/qualify.log 2>&1
(cd ma931/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma931/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma931/zeros3.arm64 zeros3.go)>ma931/raw/build.log 2>&1
sha256sum ma879/pristine/zeros3.go ma931/source/zeros3.go ma931/zeros3.{amd64,arm64} >ma931/raw/SHA256SUMS
