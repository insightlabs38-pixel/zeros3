#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma948/qualify.exit ] && [ "$(cat ma948/qualify.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma948/qualify.exit.tmp; mv ma948/qualify.exit.tmp ma948/qualify.exit' EXIT
test "$(cat ma941/run.exit)" = 0
cat <<'HASHES' | sha256sum -c >ma948/raw/input-pins.txt
103f78acf5a3ab0f29b31790a0fcbb2b79791a923fadbe278451961a39a52726  lr-git-semantic/data/curl-lvl1.pack
7196fad069edf7867bb85943544dc6716248edb236ae09de7f29aaf51e8d911d  lr-git-semantic/data/nginx-lvl9.pack
0747085f71a44c9e3e431429e30e4ea9cecb435dafa58db87509cd61447862b3  ma820/source/testing-harnesses/z3/gitz3/testdata/sha256-ofs.pack
7268b12d25a41cbea2e7fd7daccd9f9d84638c4a8fa5e56faa126e0db055b035  ma820/source/testing-harnesses/testdata/i1c-git/lab-git.json
HASHES
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma948/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma948/source/
[ -e ma948/source/testdata ] || ln -s ../../ma796/qual/testdata ma948/source/testdata
[ -e ma948/source/testing-harnesses ] || ln -s ../../ma820/source/testing-harnesses ma948/source/testing-harnesses
python ma948/clean.py
gofmt -w ma948/source/{zeros3.go,ma948_test.go}
cp ma948/source/zeros3.go ma948/tmp/source-before.go
(cd ma948/source; ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=110s)>ma948/raw/producer-regenerate.log 2>&1
for t in ma948/tmp/source-before.go ma948/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma948/tmp/no-stamp-"$f".go;done
cmp ma948/tmp/no-stamp-tmp.go ma948/tmp/no-stamp-source.go
diff -u --label a/zeros3.go --label b/zeros3.go ma879/pristine/zeros3.go ma948/source/zeros3.go >ma948/df64-git-native-parse-window.patch || test "$?" = 1
cp ma879/pristine/zeros3.go ma948/reconstruct/zeros3.go
patch --batch --fuzz=0 -s -d ma948/reconstruct -p1 <ma948/df64-git-native-parse-window.patch
cmp ma948/reconstruct/zeros3.go ma948/source/zeros3.go
(cd ma948/source;go test -race -short -v -run '^(TestMA948ManifestParseWindow|TestRepGitLabWireAndReaderAt|TestDF64SpanDescriptor|TestDF45ProducerIdentity)$' -count=1 -timeout=190s)>ma948/raw/qualify.log 2>&1
(cd ma948/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma948/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma948/zeros3.arm64 zeros3.go)>ma948/raw/build.log 2>&1
sha256sum ma879/pristine/zeros3.go ma948/source/zeros3.go ma948/zeros3.{amd64,arm64} >ma948/raw/SHA256SUMS
