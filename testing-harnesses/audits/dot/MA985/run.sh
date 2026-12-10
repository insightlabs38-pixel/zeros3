#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma985/qualify.exit ] && [ "$(cat ma985/qualify.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma985/qualify.exit.tmp; mv ma985/qualify.exit.tmp ma985/qualify.exit' EXIT
test "$(cat ma980/qualify.exit)" = 0
test "$(cat ma974/qualify.exit)" = 0
bash ma981/materialize.sh
sha256sum -c ma975/raw/fixtures.sha >ma985/raw/fixture-pins.txt
cp ma879/pristine/*_test.go ma985/source/
cp df6566/pristine/{go.mod,*_test.go} ma985/source/
[ -e ma985/source/testdata ] || ln -s ../../ma796/qual/testdata ma985/source/testdata
[ -e ma985/source/testing-harnesses ] || ln -s ../../ma820/source/testing-harnesses ma985/source/testing-harnesses
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma985/tmp"
if ! [ -s ma985/df6566-sqlite-short-reader-stack.patch ];then
 python3 ma985/compose.py
 gofmt -w ma985/source/zeros3.go
 cp ma985/source/zeros3.go ma985/tmp/source-before.go
 (cd ma985/source;ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=120s)>ma985/raw/producer-regenerate.log 2>&1
 for t in ma985/tmp/source-before.go ma985/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma985/tmp/no-stamp-"$f".go;done
 cmp ma985/tmp/no-stamp-tmp.go ma985/tmp/no-stamp-source.go
 diff -u --label a/zeros3.go --label b/zeros3.go df6566/pristine/zeros3.go ma985/source/zeros3.go >ma985/df6566-sqlite-short-reader-stack.patch.pending || test "$?" = 1
 mv ma985/df6566-sqlite-short-reader-stack.patch.pending ma985/df6566-sqlite-short-reader-stack.patch
fi
cp df6566/pristine/zeros3.go ma985/reconstruct/zeros3.go
patch --batch --fuzz=0 -s -d ma985/reconstruct -p1 <ma985/df6566-sqlite-short-reader-stack.patch
cmp ma985/reconstruct/zeros3.go ma985/source/zeros3.go
for group in functional compatibility;do
 [ ! -f "ma985/raw/$group.ready" ] || continue
 case "$group" in
 functional) filter='^(TestMA980ShortSQLiteSigned|TestMA980WideSQLiteRoster|TestMA974ProofBeforeVisible)$';;
 compatibility) filter='^(TestDF64SpanDescriptor|TestDF45ProducerIdentity)$';;
 esac
 (cd ma985/source;go test -race -short -v -run "$filter" -count=1 -timeout=180s)>"ma985/raw/$group.log" 2>&1
 sha256sum "ma985/raw/$group.log" >"ma985/raw/$group.ready"
done
(cd ma985/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma985/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma985/zeros3.arm64 zeros3.go)>ma985/raw/build.log 2>&1
sha256sum df6566/pristine/zeros3.go ma985/source/zeros3.go ma985/zeros3.{amd64,arm64} >ma985/raw/SHA256SUMS
