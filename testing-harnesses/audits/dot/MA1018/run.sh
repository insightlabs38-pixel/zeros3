#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma1018/qualify.exit ] && [ "$(cat ma1018/qualify.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma1018/qualify.exit.tmp; mv ma1018/qualify.exit.tmp ma1018/qualify.exit' EXIT
bash ma981/materialize.sh
true
cp ma879/pristine/*_test.go ma1018/source/
cp df6566/pristine/{go.mod,*_test.go} ma1018/source/
[ -e ma1018/source/testdata ] || ln -s ../../ma796/qual/testdata ma1018/source/testdata
[ -e ma1018/source/testing-harnesses ] || ln -s ../../ma820/source/testing-harnesses ma1018/source/testing-harnesses
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma1018/tmp"
sha256sum ma849/archives/{jq-1.7.tar.gz,jq-1.8.1.tar.gz,release-1.26.3.tar.gz,release-1.29.4.tar.gz} >ma1018/raw/input-pins.txt
if ! [ -s ma1018/df6566-bitpatch-exact-target-gate.patch ];then
 python3 ma1018/clean.py
 gofmt -w ma1018/source/{zeros3.go,ma1018_test.go,ma1018_oracle_test.go}
 cp ma1018/source/zeros3.go ma1018/tmp/source-before.go
 (cd ma1018/source;ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=120s)>ma1018/raw/producer-regenerate.log 2>&1
 for t in ma1018/tmp/source-before.go ma1018/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma1018/tmp/no-stamp-"$f".go;done
 cmp ma1018/tmp/no-stamp-tmp.go ma1018/tmp/no-stamp-source.go
 diff -u --label a/zeros3.go --label b/zeros3.go df6566/pristine/zeros3.go ma1018/source/zeros3.go >ma1018/df6566-bitpatch-exact-target-gate.patch.pending || test "$?" = 1
 mv ma1018/df6566-bitpatch-exact-target-gate.patch.pending ma1018/df6566-bitpatch-exact-target-gate.patch
fi
cp df6566/pristine/zeros3.go ma1018/reconstruct/zeros3.go
patch --batch --fuzz=0 -s -d ma1018/reconstruct -p1 <ma1018/df6566-bitpatch-exact-target-gate.patch
cmp ma1018/reconstruct/zeros3.go ma1018/source/zeros3.go
for group in functional compatibility;do
 [ ! -f "ma1018/raw/$group.ready" ] || continue
 case "$group" in
 functional) filter='^(TestMA1018ReachableSeeds|TestMA1018ReleasedBitPlanner|TestGF2ShiftedProgram)$';;
 compatibility) filter='^(TestDF64SpanDescriptor|TestDF45ProducerIdentity)$';;
 esac
 (cd ma1018/source;go test -race -short -v -run "$filter" -count=1 -timeout=180s)>"ma1018/raw/$group.log" 2>&1
 sha256sum "ma1018/raw/$group.log" >"ma1018/raw/$group.ready"
done
(cd ma1018/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma1018/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma1018/zeros3.arm64 zeros3.go)>ma1018/raw/build.log 2>&1
sha256sum df6566/pristine/zeros3.go ma1018/source/zeros3.go ma1018/zeros3.{amd64,arm64} >ma1018/raw/SHA256SUMS
