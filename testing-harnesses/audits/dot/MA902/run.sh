#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma902/qualify.exit ] && [ "$(cat ma902/qualify.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma902/qualify.exit.tmp; mv ma902/qualify.exit.tmp ma902/qualify.exit' EXIT
test "$(cat ma899/run.exit)" = 0
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma902/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma902/source/
for f in testdata testing-harnesses;do
 [ -e ma902/source/"$f" ] || ln -s "../../ma796/qual/$f" ma902/source/"$f"
done
cp ma899/data/*.db ma902/data/
sha256sum ma902/data/*.db >ma902/raw/fixtures.txt
python ma902/clean.py
gofmt -w ma902/source/{zeros3.go,ma902_test.go}
cp ma902/source/zeros3.go ma902/tmp/source-before.go
(cd ma902/source; ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=110s)>ma902/raw/producer-regenerate.log 2>&1
for t in ma902/tmp/source-before.go ma902/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma902/tmp/no-stamp-"$f".go;done
cmp ma902/tmp/no-stamp-tmp.go ma902/tmp/no-stamp-source.go
diff -u --label a/zeros3.go --label b/zeros3.go ma879/pristine/zeros3.go ma902/source/zeros3.go >ma902/df64-sqlite-body-range.patch || test "$?" = 1
cp ma879/pristine/zeros3.go ma902/reconstruct/zeros3.go
patch --batch --fuzz=0 -s -d ma902/reconstruct -p1 <ma902/df64-sqlite-body-range.patch
cmp ma902/reconstruct/zeros3.go ma902/source/zeros3.go
(cd ma902/source;go test -race -short -v -run '^(TestMA902NativeSQLiteBodyProof|TestRepSmokeSQLiteRoundTrip|TestDF45ProducerIdentity)$' -count=1 -timeout=190s)>ma902/raw/qualify.log 2>&1
(cd ma902/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma902/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma902/zeros3.arm64 zeros3.go)>ma902/raw/build.log 2>&1
sha256sum ma879/pristine/zeros3.go ma902/source/zeros3.go ma902/zeros3.{amd64,arm64} >ma902/raw/SHA256SUMS
