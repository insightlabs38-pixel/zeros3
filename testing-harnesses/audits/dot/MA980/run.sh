#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma980/qualify.exit ] && [ "$(cat ma980/qualify.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma980/qualify.exit.tmp; mv ma980/qualify.exit.tmp ma980/qualify.exit' EXIT
test "$(cat ma976/run.exit)" = 0
python3 ma980/fixtures.py >ma980/raw/fixtures.log
sha256sum ma980/data/*.db >ma980/raw/input-pins.txt
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma980/tmp"
cp ma879/pristine/{go.mod,*_test.go} ma980/source/
[ -e ma980/source/testdata ] || ln -s ../../ma796/qual/testdata ma980/source/testdata
[ -e ma980/source/testing-harnesses ] || ln -s ../../ma820/source/testing-harnesses ma980/source/testing-harnesses
python ma980/clean.py
gofmt -w ma980/source/{zeros3.go,ma980_test.go}
cp ma980/source/zeros3.go ma980/tmp/source-before.go
(cd ma980/source; ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=110s)>ma980/raw/producer-regenerate.log 2>&1
for t in ma980/tmp/source-before.go ma980/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma980/tmp/no-stamp-"$f".go;done
cmp ma980/tmp/no-stamp-tmp.go ma980/tmp/no-stamp-source.go
diff -u --label a/zeros3.go --label b/zeros3.go ma879/pristine/zeros3.go ma980/source/zeros3.go >ma980/df64-sqlite-borrow-member-roster.patch || test "$?" = 1
cp ma879/pristine/zeros3.go ma980/reconstruct/zeros3.go
patch --batch --fuzz=0 -s -d ma980/reconstruct -p1 <ma980/df64-sqlite-borrow-member-roster.patch
cmp ma980/reconstruct/zeros3.go ma980/source/zeros3.go
(cd ma980/source;go test -race -short -v -run '^(TestMA980ShortSQLiteSigned|TestMA980WideSQLiteRoster|TestDF64SpanDescriptor|TestDF45ProducerIdentity)$' -count=1 -timeout=190s)>ma980/raw/qualify.log 2>&1
(cd ma980/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma980/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma980/zeros3.arm64 zeros3.go)>ma980/raw/build.log 2>&1
sha256sum ma879/pristine/zeros3.go ma980/source/zeros3.go ma980/zeros3.{amd64,arm64} >ma980/raw/SHA256SUMS
