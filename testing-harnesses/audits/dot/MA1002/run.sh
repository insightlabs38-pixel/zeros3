#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1002/qualify.exit ] && [ "$(cat ma1002/qualify.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1002/qualify.exit.tmp; mv ma1002/qualify.exit.tmp ma1002/qualify.exit' EXIT
bash ma981/materialize.sh
true
cp ma879/pristine/*_test.go ma1002/source/
cp df6566/pristine/{go.mod,*_test.go} ma1002/source/
sed -i 's/t2.units, t2.hashes = m, units/t2.units = m/' ma1002/source/zeros3_b9_test.go
[ -e ma1002/source/testdata ] || ln -s ../../ma796/qual/testdata ma1002/source/testdata
[ -e ma1002/source/testing-harnesses ] || ln -s ../../ma820/source/testing-harnesses ma1002/source/testing-harnesses
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1002/tmp"
{ sha256sum -c ma990/raw/fixture-pins.txt; sha256sum -c ma992/raw/fixture-pins.txt; } >ma1002/raw/input-pins.txt
if ! [ -s ma1002/df6566-executable-footprint-portfolio.patch ];then
 python3 ma1002/materialize.py >ma1002/raw/patch-pins.txt
 gofmt -w ma1002/source/zeros3.go
 cp ma1002/source/zeros3.go ma1002/tmp/source-before.go
 (cd ma1002/source;ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=120s)>ma1002/raw/producer-regenerate.log 2>&1
 for t in ma1002/tmp/source-before.go ma1002/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma1002/tmp/no-stamp-"$f".go;done
 cmp ma1002/tmp/no-stamp-tmp.go ma1002/tmp/no-stamp-source.go

 {
 diff -u --label a/zeros3.go --label b/zeros3.go df6566/pristine/zeros3.go ma1002/source/zeros3.go || test "$?" = 1
 diff -u --label a/zeros3_b9_test.go --label b/zeros3_b9_test.go ma879/pristine/zeros3_b9_test.go ma1002/source/zeros3_b9_test.go || test "$?" = 1
 } >ma1002/df6566-executable-footprint-portfolio.patch.pending
 mv ma1002/df6566-executable-footprint-portfolio.patch.pending ma1002/df6566-executable-footprint-portfolio.patch
fi
cp df6566/pristine/zeros3.go ma879/pristine/zeros3_b9_test.go ma1002/reconstruct/
patch --batch --fuzz=0 -s -d ma1002/reconstruct -p1 <ma1002/df6566-executable-footprint-portfolio.patch
for f in zeros3.go zeros3_b9_test.go;do cmp ma1002/reconstruct/$f ma1002/source/$f;done
for group in functional compatibility;do
 [ ! -f "ma1002/raw/$group.ready" ] || continue
 case "$group" in
 functional) filter='^(TestMA992ExeSplitWrites|TestMA994ExecutableReplay|TestMA998ExeRestartBuilder|TestMA998RestartParity|TestB9ExeRestoreEdges)$';;
 compatibility) filter='^(TestDF64SpanDescriptor|TestDF45ProducerIdentity)$';;
 esac
 (cd ma1002/source;go test -race -short -v -run "$filter" -count=1 -timeout=180s)>"ma1002/raw/$group.log" 2>&1
 sha256sum "ma1002/raw/$group.log" >"ma1002/raw/$group.ready"
done
(cd ma1002/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma1002/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma1002/zeros3.arm64 zeros3.go)>ma1002/raw/build.log 2>&1
sha256sum df6566/pristine/zeros3.go ma1002/source/zeros3.go ma1002/zeros3.{amd64,arm64} >ma1002/raw/SHA256SUMS
