#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 1200 9
if [ -f ma851/qualify.exit ] && [ "$(cat ma851/qualify.exit)" = 0 ];then exit 0;fi
trap 'rc=$?;printf "%s\n" "$rc" >ma851/qualify.exit.tmp;mv ma851/qualify.exit.tmp ma851/qualify.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma851/tmp"
test "$(cat ma850/run.exit)" = 0
# Independent base: do not compose the earlier Git portfolio.
printf '%s  %s\n' e137843626b324328c956f558a4ed58688935976419c7b8b9aba12062610bc8d df63/zeros3.go|sha256sum -c -
gofmt -w ma851/source/{zeros3.go,ma851_test.go}
cp ma851/source/zeros3.go ma851/tmp/source-before.go
(cd ma851/source;ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=95s)>ma851/raw/producer-regenerate.log 2>&1
for t in ma851/tmp/source-before.go ma851/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma851/tmp/no-stamp-"$f".go;done
cmp ma851/tmp/no-stamp-tmp.go ma851/tmp/no-stamp-source.go
diff -u --label a/zeros3.go --label b/zeros3.go df63/zeros3.go ma851/source/zeros3.go >ma851/df63-stream-sized.patch || test "$?" = 1
cp df63/zeros3.go ma851/reconstruct/
patch --batch --fuzz=0 -s -d ma851/reconstruct -p1 <ma851/df63-stream-sized.patch
cmp ma851/reconstruct/zeros3.go ma851/source/zeros3.go
(cd ma851/source;go test -race -short -v -run '^(TestMA851.*|TestRepSmokeSQLiteRoundTrip|TestRepS3TranscriptIdenticalInEveryMode|TestDF45ProducerIdentity)$' -count=1 -timeout=180s)>ma851/raw/qualify.log 2>&1
(cd ma851/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma851/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma851/zeros3.arm64 zeros3.go)>ma851/raw/build.log 2>&1
sha256sum df63/zeros3.go ma851/source/zeros3.go ma851/zeros3.{amd64,arm64} >ma851/raw/SHA256SUMS
