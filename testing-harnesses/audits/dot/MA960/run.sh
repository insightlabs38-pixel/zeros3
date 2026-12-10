#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma960/qualify.exit ] && [ "$(cat ma960/qualify.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma960/qualify.exit.tmp; mv ma960/qualify.exit.tmp ma960/qualify.exit' EXIT
test "$(cat ma951/run.exit)" = 0
cat <<'HASHES' | sha256sum -c >ma960/raw/input-pins.txt
3d531799d2cf2cac8e294ec6e3229e07bfca60dc6c783fe69e7712738bef7283  ma808/inputs/git.tar.gz
HASHES
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma960/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma960/source/
[ -e ma960/source/testdata ] || ln -s ../../ma796/qual/testdata ma960/source/testdata
[ -e ma960/source/testing-harnesses ] || ln -s ../../ma820/source/testing-harnesses ma960/source/testing-harnesses
python ma960/clean.py
gofmt -w ma960/source/{zeros3.go,ma960_test.go}
cp ma960/source/zeros3.go ma960/tmp/source-before.go
(cd ma960/source; ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=110s)>ma960/raw/producer-regenerate.log 2>&1
for t in ma960/tmp/source-before.go ma960/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma960/tmp/no-stamp-"$f".go;done
cmp ma960/tmp/no-stamp-tmp.go ma960/tmp/no-stamp-source.go
diff -u --label a/zeros3.go --label b/zeros3.go ma879/pristine/zeros3.go ma960/source/zeros3.go >ma960/df64-zip-typed-cache-charge.patch || test "$?" = 1
cp ma879/pristine/zeros3.go ma960/reconstruct/zeros3.go
patch --batch --fuzz=0 -s -d ma960/reconstruct -p1 <ma960/df64-zip-typed-cache-charge.patch
cmp ma960/reconstruct/zeros3.go ma960/source/zeros3.go
(cd ma960/source;go test -race -short -v -run '^(TestMA960ZipRetainedBudget|TestDF64SpanDescriptor|TestDF45ProducerIdentity)$' -count=1 -timeout=240s)>ma960/raw/qualify.log 2>&1
(cd ma960/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma960/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma960/zeros3.arm64 zeros3.go)>ma960/raw/build.log 2>&1
sha256sum ma879/pristine/zeros3.go ma960/source/zeros3.go ma960/zeros3.{amd64,arm64} >ma960/raw/SHA256SUMS
