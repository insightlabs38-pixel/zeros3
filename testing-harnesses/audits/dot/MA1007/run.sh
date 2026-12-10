#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1007/qualify.exit ] && [ "$(cat ma1007/qualify.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1007/qualify.exit.tmp; mv ma1007/qualify.exit.tmp ma1007/qualify.exit' EXIT
bash ma981/materialize.sh
true
cp ma879/pristine/*_test.go ma1007/source/
cp df6566/pristine/{go.mod,*_test.go} ma1007/source/
[ -e ma1007/source/testdata ] || ln -s ../../ma796/qual/testdata ma1007/source/testdata
[ -e ma1007/source/testing-harnesses ] || ln -s ../../ma820/source/testing-harnesses ma1007/source/testing-harnesses
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1007/tmp"
sha256sum -c ma990/raw/fixture-pins.txt >ma1007/raw/input-pins.txt
if ! [ -s ma1007/df6566-window-ghost-ring.patch ];then
 python3 ma1007/clean.py
 gofmt -w ma1007/source/{zeros3.go,ma1007_test.go}
 cp ma1007/source/zeros3.go ma1007/tmp/source-before.go
 (cd ma1007/source;ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=120s)>ma1007/raw/producer-regenerate.log 2>&1
 for t in ma1007/tmp/source-before.go ma1007/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma1007/tmp/no-stamp-"$f".go;done
 cmp ma1007/tmp/no-stamp-tmp.go ma1007/tmp/no-stamp-source.go
 diff -u --label a/zeros3.go --label b/zeros3.go df6566/pristine/zeros3.go ma1007/source/zeros3.go >ma1007/df6566-window-ghost-ring.patch.pending || test "$?" = 1
 mv ma1007/df6566-window-ghost-ring.patch.pending ma1007/df6566-window-ghost-ring.patch
fi
cp df6566/pristine/zeros3.go ma1007/reconstruct/zeros3.go
patch --batch --fuzz=0 -s -d ma1007/reconstruct -p1 <ma1007/df6566-window-ghost-ring.patch
cmp ma1007/reconstruct/zeros3.go ma1007/source/zeros3.go
for group in functional compatibility;do
 [ ! -f "ma1007/raw/$group.ready" ] || continue
 case "$group" in
 functional) filter='^(TestMA1007Windows|TestMA1007GhostFIFO)$';;
 compatibility) filter='^(TestDF64SpanDescriptor|TestDF45ProducerIdentity)$';;
 esac
 (cd ma1007/source;go test -race -short -v -run "$filter" -count=1 -timeout=180s)>"ma1007/raw/$group.log" 2>&1
 sha256sum "ma1007/raw/$group.log" >"ma1007/raw/$group.ready"
done
(cd ma1007/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma1007/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma1007/zeros3.arm64 zeros3.go)>ma1007/raw/build.log 2>&1
sha256sum df6566/pristine/zeros3.go ma1007/source/zeros3.go ma1007/zeros3.{amd64,arm64} >ma1007/raw/SHA256SUMS
