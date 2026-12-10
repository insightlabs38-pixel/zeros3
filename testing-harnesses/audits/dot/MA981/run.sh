#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma981/qualify.exit ] && [ "$(cat ma981/qualify.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma981/qualify.exit.tmp; mv ma981/qualify.exit.tmp ma981/qualify.exit' EXIT
test "$(cat ma973/qualify.exit)" = 0
test "$(cat ma974/qualify.exit)" = 0
bash ma981/materialize.sh
cat <<'HASHES' | sha256sum -c >ma981/raw/fixture-pins.txt
56efa60f3b46f3aac3698ae359bf57fd4cd57df5972650c1d304584f34f36310  ma849/archives/curl-8_17_0.tar.gz
b9caf1f5f603cef278ecec41e5f83bc577985ac3638ed1cd5dd9acfd88b4882a  ma849/archives/release-1.29.4.tar.gz
fce60dc771129b50010a91efc575657550a83ce6b81eb4a77c4ebd0af44582c3  ma849/archives/curl-8_15_0.tar.gz
44f02d3567506623bf8d2032ddbc32671e4e4f830f1a4f5ad26a2cc92b1e2017  ma849/archives/release-1.26.3.tar.gz
HASHES
sha256sum -c ma975/raw/fixtures.sha >>ma981/raw/fixture-pins.txt
cp ma879/pristine/*_test.go ma981/source/
cp df6566/pristine/{go.mod,*_test.go} ma981/source/
[ -e ma981/source/testdata ] || ln -s ../../ma796/qual/testdata ma981/source/testdata
[ -e ma981/source/testing-harnesses ] || ln -s ../../ma820/source/testing-harnesses ma981/source/testing-harnesses
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma981/tmp"
if ! [ -s ma981/df6566-audit-short-ranges.patch ];then
 python3 ma981/compose.py
 gofmt -w ma981/source/zeros3.go
 cp ma981/source/zeros3.go ma981/tmp/source-before.go
 (cd ma981/source;ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=120s)>ma981/raw/producer-regenerate.log 2>&1
 for t in ma981/tmp/source-before.go ma981/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma981/tmp/no-stamp-"$f".go;done
 cmp ma981/tmp/no-stamp-tmp.go ma981/tmp/no-stamp-source.go
 diff -u --label a/zeros3.go --label b/zeros3.go df6566/pristine/zeros3.go ma981/source/zeros3.go >ma981/df6566-audit-short-ranges.patch.pending || test "$?" = 1
 mv ma981/df6566-audit-short-ranges.patch.pending ma981/df6566-audit-short-ranges.patch
fi
cp df6566/pristine/zeros3.go ma981/reconstruct/zeros3.go
patch --batch --fuzz=0 -s -d ma981/reconstruct -p1 <ma981/df6566-audit-short-ranges.patch
cmp ma981/reconstruct/zeros3.go ma981/source/zeros3.go
for group in functional compatibility;do
 [ ! -f "ma981/raw/$group.ready" ] || continue
 case "$group" in
 functional) filter='^(TestMA962ZipParallel|TestMA965ZipFrontClip|TestMA969StoredRange|TestMA974ShortSQLiteSigned|TestMA974ProofBeforeVisible)$';;
 compatibility) filter='^(TestDF64SpanDescriptor|TestDF45ProducerIdentity)$';;
 esac
 (cd ma981/source;go test -race -short -v -run "$filter" -count=1 -timeout=180s)>"ma981/raw/$group.log" 2>&1
 sha256sum "ma981/raw/$group.log" >"ma981/raw/$group.ready"
done
(cd ma981/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma981/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma981/zeros3.arm64 zeros3.go)>ma981/raw/build.log 2>&1
sha256sum df6566/pristine/zeros3.go ma981/source/zeros3.go ma981/zeros3.{amd64,arm64} >ma981/raw/SHA256SUMS
