#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma992/qualify.exit ] && [ "$(cat ma992/qualify.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma992/qualify.exit.tmp; mv ma992/qualify.exit.tmp ma992/qualify.exit' EXIT
bash ma981/materialize.sh
true
cp ma879/pristine/*_test.go ma992/source/
cp df6566/pristine/{go.mod,*_test.go} ma992/source/
[ -e ma992/source/testdata ] || ln -s ../../ma796/qual/testdata ma992/source/testdata
[ -e ma992/source/testing-harnesses ] || ln -s ../../ma820/source/testing-harnesses ma992/source/testing-harnesses
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma992/tmp"
if [ ! -f ma992/raw/fixture-pins.txt ];then
 cp "$(go env GOTOOLDIR)/link" ma992/data/link-linux
 CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -ldflags=-buildid= -o ma992/data/asm-windows.exe cmd/asm >ma992/raw/windows-fixture-build.log 2>&1
 sha256sum ma992/data/{link-linux,asm-windows.exe} >ma992/raw/fixture-pins.txt.pending
 mv ma992/raw/fixture-pins.txt.pending ma992/raw/fixture-pins.txt
fi
sha256sum -c ma992/raw/fixture-pins.txt >ma992/raw/input-pins.txt
if ! [ -s ma992/df6566-executable-split-canonical-writes.patch ];then
 python3 ma992/clean.py
 gofmt -w ma992/source/zeros3.go
 cp ma992/source/zeros3.go ma992/tmp/source-before.go
 (cd ma992/source;ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=120s)>ma992/raw/producer-regenerate.log 2>&1
 for t in ma992/tmp/source-before.go ma992/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma992/tmp/no-stamp-"$f".go;done
 cmp ma992/tmp/no-stamp-tmp.go ma992/tmp/no-stamp-source.go
 diff -u --label a/zeros3.go --label b/zeros3.go df6566/pristine/zeros3.go ma992/source/zeros3.go >ma992/df6566-executable-split-canonical-writes.patch.pending || test "$?" = 1
 mv ma992/df6566-executable-split-canonical-writes.patch.pending ma992/df6566-executable-split-canonical-writes.patch
fi
cp df6566/pristine/zeros3.go ma992/reconstruct/zeros3.go
patch --batch --fuzz=0 -s -d ma992/reconstruct -p1 <ma992/df6566-executable-split-canonical-writes.patch
cmp ma992/reconstruct/zeros3.go ma992/source/zeros3.go
for group in functional compatibility;do
 [ ! -f "ma992/raw/$group.ready" ] || continue
 case "$group" in
 functional) filter='^(TestMA992ExeSplitWrites)$';;
 compatibility) filter='^(TestDF64SpanDescriptor|TestDF45ProducerIdentity)$';;
 esac
 (cd ma992/source;go test -race -short -v -run "$filter" -count=1 -timeout=180s)>"ma992/raw/$group.log" 2>&1
 sha256sum "ma992/raw/$group.log" >"ma992/raw/$group.ready"
done
(cd ma992/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma992/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma992/zeros3.arm64 zeros3.go)>ma992/raw/build.log 2>&1
sha256sum df6566/pristine/zeros3.go ma992/source/zeros3.go ma992/zeros3.{amd64,arm64} >ma992/raw/SHA256SUMS
