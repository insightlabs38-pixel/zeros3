#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1004/qualify.exit ] && [ "$(cat ma1004/qualify.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1004/qualify.exit.tmp; mv ma1004/qualify.exit.tmp ma1004/qualify.exit' EXIT
bash ma981/materialize.sh
true
cp ma879/pristine/*_test.go ma1004/source/
cp df6566/pristine/{go.mod,*_test.go} ma1004/source/
[ -e ma1004/source/testdata ] || ln -s ../../ma796/qual/testdata ma1004/source/testdata
[ -e ma1004/source/testing-harnesses ] || ln -s ../../ma820/source/testing-harnesses ma1004/source/testing-harnesses
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1004/tmp"
sha256sum -c ma990/raw/fixture-pins.txt >ma1004/raw/input-pins.txt
if ! [ -s ma1004/df6566-executable-symbol-selection.patch ];then
 python3 ma1004/clean.py
 gofmt -w ma1004/source/{zeros3.go,ma1004_test.go,ma1004_oracle_test.go}
 cp ma1004/source/zeros3.go ma1004/tmp/source-before.go
 (cd ma1004/source;ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=120s)>ma1004/raw/producer-regenerate.log 2>&1
 for t in ma1004/tmp/source-before.go ma1004/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma1004/tmp/no-stamp-"$f".go;done
 cmp ma1004/tmp/no-stamp-tmp.go ma1004/tmp/no-stamp-source.go
 diff -u --label a/zeros3.go --label b/zeros3.go df6566/pristine/zeros3.go ma1004/source/zeros3.go >ma1004/df6566-executable-symbol-selection.patch.pending || test "$?" = 1
 mv ma1004/df6566-executable-symbol-selection.patch.pending ma1004/df6566-executable-symbol-selection.patch
fi
cp df6566/pristine/zeros3.go ma1004/reconstruct/zeros3.go
patch --batch --fuzz=0 -s -d ma1004/reconstruct -p1 <ma1004/df6566-executable-symbol-selection.patch
cmp ma1004/reconstruct/zeros3.go ma1004/source/zeros3.go
for group in functional compatibility;do
 [ ! -f "ma1004/raw/$group.ready" ] || continue
 case "$group" in
 functional) filter='^(TestMA1004ExeSymbolScan|TestMA1004SymbolParity|TestB9ExeRestoreEdges)$';;
 compatibility) filter='^(TestDF64SpanDescriptor|TestDF45ProducerIdentity)$';;
 esac
 (cd ma1004/source;go test -race -short -v -run "$filter" -count=1 -timeout=180s)>"ma1004/raw/$group.log" 2>&1
 sha256sum "ma1004/raw/$group.log" >"ma1004/raw/$group.ready"
done
(cd ma1004/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma1004/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma1004/zeros3.arm64 zeros3.go)>ma1004/raw/build.log 2>&1
sha256sum df6566/pristine/zeros3.go ma1004/source/zeros3.go ma1004/zeros3.{amd64,arm64} >ma1004/raw/SHA256SUMS
