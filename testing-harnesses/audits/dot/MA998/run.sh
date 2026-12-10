#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma998/qualify.exit ] && [ "$(cat ma998/qualify.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma998/qualify.exit.tmp; mv ma998/qualify.exit.tmp ma998/qualify.exit' EXIT
bash ma981/materialize.sh
true
cp ma879/pristine/*_test.go ma998/source/
cp df6566/pristine/{go.mod,*_test.go} ma998/source/
[ -e ma998/source/testdata ] || ln -s ../../ma796/qual/testdata ma998/source/testdata
[ -e ma998/source/testing-harnesses ] || ln -s ../../ma820/source/testing-harnesses ma998/source/testing-harnesses
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma998/tmp"
sha256sum -c ma990/raw/fixture-pins.txt >ma998/raw/input-pins.txt
if ! [ -s ma998/df6566-executable-stream-restarts.patch ];then
 python3 ma998/clean.py
 gofmt -w ma998/source/zeros3.go
 cp ma998/source/zeros3.go ma998/tmp/source-before.go
 (cd ma998/source;ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=120s)>ma998/raw/producer-regenerate.log 2>&1
 for t in ma998/tmp/source-before.go ma998/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma998/tmp/no-stamp-"$f".go;done
 cmp ma998/tmp/no-stamp-tmp.go ma998/tmp/no-stamp-source.go
 diff -u --label a/zeros3.go --label b/zeros3.go df6566/pristine/zeros3.go ma998/source/zeros3.go >ma998/df6566-executable-stream-restarts.patch.pending || test "$?" = 1
 mv ma998/df6566-executable-stream-restarts.patch.pending ma998/df6566-executable-stream-restarts.patch
fi
cp df6566/pristine/zeros3.go ma998/reconstruct/zeros3.go
patch --batch --fuzz=0 -s -d ma998/reconstruct -p1 <ma998/df6566-executable-stream-restarts.patch
cmp ma998/reconstruct/zeros3.go ma998/source/zeros3.go
for group in functional compatibility;do
 [ ! -f "ma998/raw/$group.ready" ] || continue
 case "$group" in
 functional) filter='^(TestMA998ExeRestartBuilder|TestMA998RestartParity|TestB9ExeRestoreEdges)$';;
 compatibility) filter='^(TestDF64SpanDescriptor|TestDF45ProducerIdentity)$';;
 esac
 (cd ma998/source;go test -race -short -v -run "$filter" -count=1 -timeout=180s)>"ma998/raw/$group.log" 2>&1
 sha256sum "ma998/raw/$group.log" >"ma998/raw/$group.ready"
done
(cd ma998/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma998/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma998/zeros3.arm64 zeros3.go)>ma998/raw/build.log 2>&1
sha256sum df6566/pristine/zeros3.go ma998/source/zeros3.go ma998/zeros3.{amd64,arm64} >ma998/raw/SHA256SUMS
