#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1025/qualify.exit ] && [ "$(cat ma1025/qualify.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1025/qualify.exit.tmp; mv ma1025/qualify.exit.tmp ma1025/qualify.exit' EXIT
bash ma981/materialize.sh
true
cp ma879/pristine/*_test.go ma1025/source/
cp df6566/pristine/{go.mod,*_test.go} ma1025/source/
[ -e ma1025/source/testdata ] || ln -s ../../ma796/qual/testdata ma1025/source/testdata
[ -e ma1025/source/testing-harnesses ] || ln -s ../../ma820/source/testing-harnesses ma1025/source/testing-harnesses
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1025/tmp"
sha256sum ma849/archives/{jq-1.6.tar.gz,jq-1.7.tar.gz,jq-1.8.1.tar.gz,curl-8_10_1.tar.gz,curl-8_15_0.tar.gz,curl-8_17_0.tar.gz} >ma1025/raw/input-pins.txt
if ! [ -s ma1025/df6566-detached-deflate-scratch.patch ];then
 python3 ma1025/clean.py
 gofmt -w ma1025/source/{zeros3.go,ma1025_test.go,ma1025_oracle_test.go}
 cp ma1025/source/zeros3.go ma1025/tmp/source-before.go
 (cd ma1025/source;ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=120s)>ma1025/raw/producer-regenerate.log 2>&1
 for t in ma1025/tmp/source-before.go ma1025/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma1025/tmp/no-stamp-"$f".go;done
 cmp ma1025/tmp/no-stamp-tmp.go ma1025/tmp/no-stamp-source.go
 diff -u --label a/zeros3.go --label b/zeros3.go df6566/pristine/zeros3.go ma1025/source/zeros3.go >ma1025/df6566-detached-deflate-scratch.patch.pending || test "$?" = 1
 mv ma1025/df6566-detached-deflate-scratch.patch.pending ma1025/df6566-detached-deflate-scratch.patch
fi
cp df6566/pristine/zeros3.go ma1025/reconstruct/zeros3.go
patch --batch --fuzz=0 -s -d ma1025/reconstruct -p1 <ma1025/df6566-detached-deflate-scratch.patch
cmp ma1025/reconstruct/zeros3.go ma1025/source/zeros3.go
for group in functional compatibility;do
 [ ! -f "ma1025/raw/$group.ready" ] || continue
 case "$group" in
 functional) filter='^TestMA1025DetachedScratch$';;
 compatibility) filter='^(TestDF64SpanDescriptor|TestDF45ProducerIdentity)$';;
 esac
 (cd ma1025/source;go test -race -short -v -run "$filter" -count=1 -timeout=180s)>"ma1025/raw/$group.log" 2>&1
 sha256sum "ma1025/raw/$group.log" >"ma1025/raw/$group.ready"
done
(cd ma1025/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma1025/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma1025/zeros3.arm64 zeros3.go)>ma1025/raw/build.log 2>&1
sha256sum df6566/pristine/zeros3.go ma1025/source/zeros3.go ma1025/zeros3.{amd64,arm64} >ma1025/raw/SHA256SUMS
