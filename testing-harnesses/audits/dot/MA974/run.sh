#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma974/qualify.exit ] && [ "$(cat ma974/qualify.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma974/qualify.exit.tmp; mv ma974/qualify.exit.tmp ma974/qualify.exit' EXIT
test "$(cat ma971/run.exit)" = 0
python3 ma974/fixtures.py >ma974/raw/fixtures.log
sha256sum ma974/data/*.db >ma974/raw/input-pins.txt
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma974/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma974/source/
[ -e ma974/source/testdata ] || ln -s ../../ma796/qual/testdata ma974/source/testdata
[ -e ma974/source/testing-harnesses ] || ln -s ../../ma820/source/testing-harnesses ma974/source/testing-harnesses
python ma974/clean.py
gofmt -w ma974/source/{zeros3.go,ma974_test.go}
cp ma974/source/zeros3.go ma974/tmp/source-before.go
(cd ma974/source; ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=110s)>ma974/raw/producer-regenerate.log 2>&1
for t in ma974/tmp/source-before.go ma974/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma974/tmp/no-stamp-"$f".go;done
cmp ma974/tmp/no-stamp-tmp.go ma974/tmp/no-stamp-source.go
diff -u --label a/zeros3.go --label b/zeros3.go ma879/pristine/zeros3.go ma974/source/zeros3.go >ma974/df64-sqlite-short-response-stage.patch || test "$?" = 1
cp ma879/pristine/zeros3.go ma974/reconstruct/zeros3.go
patch --batch --fuzz=0 -s -d ma974/reconstruct -p1 <ma974/df64-sqlite-short-response-stage.patch
cmp ma974/reconstruct/zeros3.go ma974/source/zeros3.go
(cd ma974/source;go test -race -short -v -run '^(TestMA974ShortSQLiteSigned|TestMA974ProofBeforeVisible|TestDF64SpanDescriptor|TestDF45ProducerIdentity)$' -count=1 -timeout=190s)>ma974/raw/qualify.log 2>&1
(cd ma974/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma974/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma974/zeros3.arm64 zeros3.go)>ma974/raw/build.log 2>&1
sha256sum ma879/pristine/zeros3.go ma974/source/zeros3.go ma974/zeros3.{amd64,arm64} >ma974/raw/SHA256SUMS
