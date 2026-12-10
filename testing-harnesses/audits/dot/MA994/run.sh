#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma994/qualify.exit ] && [ "$(cat ma994/qualify.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma994/qualify.exit.tmp; mv ma994/qualify.exit.tmp ma994/qualify.exit' EXIT
bash ma981/materialize.sh
cp ma879/pristine/*_test.go ma994/source/
cp df6566/pristine/{go.mod,*_test.go} ma994/source/
sed -i 's/t2.units, t2.hashes = m, units/t2.units = m/' ma994/source/zeros3_b9_test.go
[ -e ma994/source/testdata ] || ln -s ../../ma796/qual/testdata ma994/source/testdata
[ -e ma994/source/testing-harnesses ] || ln -s ../../ma820/source/testing-harnesses ma994/source/testing-harnesses
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma994/tmp"
sha256sum -c ma990/raw/fixture-pins.txt >ma994/raw/input-pins.txt
if ! [ -s ma994/df6566-executable-single-unit-map.patch ];then
 python3 ma994/clean.py
 gofmt -w ma994/source/{zeros3.go,ma994_test.go}
 cp ma994/source/zeros3.go ma994/tmp/source-before.go
 (cd ma994/source;ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=170s)>ma994/raw/producer-regenerate.log 2>&1
 for t in ma994/tmp/source-before.go ma994/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma994/tmp/no-stamp-"$f".go;done
 cmp ma994/tmp/no-stamp-tmp.go ma994/tmp/no-stamp-source.go
 {
 diff -u --label a/zeros3.go --label b/zeros3.go df6566/pristine/zeros3.go ma994/source/zeros3.go || test "$?" = 1
 diff -u --label a/zeros3_b9_test.go --label b/zeros3_b9_test.go ma879/pristine/zeros3_b9_test.go ma994/source/zeros3_b9_test.go||test "$?" = 1
 } >ma994/df6566-executable-single-unit-map.patch.pending
 mv ma994/df6566-executable-single-unit-map.patch.pending ma994/df6566-executable-single-unit-map.patch
fi
cp df6566/pristine/zeros3.go ma879/pristine/zeros3_b9_test.go ma994/reconstruct/
patch --batch --fuzz=0 -s -d ma994/reconstruct -p1 <ma994/df6566-executable-single-unit-map.patch
for f in zeros3.go zeros3_b9_test.go;do cmp ma994/reconstruct/$f ma994/source/$f;done
for group in functional compatibility;do
 [ ! -f "ma994/raw/$group.ready" ] || continue
 case "$group" in
 functional) filter='^(TestMA994ExecutableReplay|TestB9ExeNormalizeExact|TestB9ExeRepresentation|TestB9ExeRestoreEdges)$';;
 compatibility) filter='^(TestDF64SpanDescriptor|TestDF45ProducerIdentity)$';;
 esac
 (cd ma994/source;go test -race -short -v -run "$filter" -count=1 -timeout=180s)>"ma994/raw/$group.log" 2>&1
 sha256sum "ma994/raw/$group.log" >"ma994/raw/$group.ready"
done
(cd ma994/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma994/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma994/zeros3.arm64 zeros3.go)>ma994/raw/build.log 2>&1
sha256sum df6566/pristine/zeros3.go ma994/source/zeros3.go ma994/zeros3.{amd64,arm64} >ma994/raw/SHA256SUMS
