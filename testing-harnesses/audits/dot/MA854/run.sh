#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 1200 9
if [ -f ma854/qualify.exit ] && [ "$(cat ma854/qualify.exit)" = 0 ];then exit 0;fi
trap 'rc=$?;printf "%s\n" "$rc" >ma854/qualify.exit.tmp;mv ma854/qualify.exit.tmp ma854/qualify.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma854/tmp"
test "$(cat ma852/run.exit)" = 0
test "$(cat ma851/qualify.exit)" = 0
python ma854/clean.py
# Independent base: do not compose the earlier Git portfolio.
printf '%s  %s\n' e137843626b324328c956f558a4ed58688935976419c7b8b9aba12062610bc8d df63/zeros3.go|sha256sum -c -
gofmt -w ma854/source/{zeros3.go,ma854_test.go}
cp ma854/source/zeros3.go ma854/tmp/source-before.go
(cd ma854/source;ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=95s)>ma854/raw/producer-regenerate.log 2>&1
for t in ma854/tmp/source-before.go ma854/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma854/tmp/no-stamp-"$f".go;done
cmp ma854/tmp/no-stamp-tmp.go ma854/tmp/no-stamp-source.go
diff -u --label a/zeros3.go --label b/zeros3.go df63/zeros3.go ma854/source/zeros3.go >ma854/df63-short-stream-sized.patch || test "$?" = 1
diff -u --label a/zeros3.go --label b/zeros3.go ma851/source/zeros3.go ma854/source/zeros3.go >ma854/short-only-after-ma851.patch || test "$?" = 1
cp ma851/source/zeros3.go ma854/reconstruct/
patch --batch --fuzz=0 -s -d ma854/reconstruct -p1 <ma854/short-only-after-ma851.patch
cmp ma854/reconstruct/zeros3.go ma854/source/zeros3.go
cp df63/zeros3.go ma854/reconstruct/
patch --batch --fuzz=0 -s -d ma854/reconstruct -p1 <ma854/df63-short-stream-sized.patch
cmp ma854/reconstruct/zeros3.go ma854/source/zeros3.go
(cd ma854/source;go test -race -short -v -run '^(TestMA854.*|TestMA851.*|TestRepSmokeSQLiteRoundTrip|TestRepS3TranscriptIdenticalInEveryMode|TestDF45ProducerIdentity)$' -count=1 -timeout=180s)>ma854/raw/qualify.log 2>&1
(cd ma854/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma854/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma854/zeros3.arm64 zeros3.go)>ma854/raw/build.log 2>&1
sha256sum df63/zeros3.go ma851/source/zeros3.go ma854/source/zeros3.go ma854/zeros3.{amd64,arm64} >ma854/raw/SHA256SUMS
