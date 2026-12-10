#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 600 9
if [ -f ma828/qualify.exit ] && [ "$(cat ma828/qualify.exit)" = 0 ];then exit 0;fi
trap 'rc=$?; printf "%s\n" "$rc" >ma828/qualify.exit.tmp;mv -f ma828/qualify.exit.tmp ma828/qualify.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma828/tmp"
test "$(cat ma825/run.exit)" = 0
gofmt -w ma828/source/{zeros3.go,ma828_test.go}
cp ma828/source/zeros3.go ma828/tmp/source-before.go
(cd ma828/source;ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=95s)>ma828/raw/producer-regenerate.log 2>&1
for t in ma828/tmp/source-before.go ma828/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma828/tmp/no-stamp-"$f".go;done
cmp ma828/tmp/no-stamp-tmp.go ma828/tmp/no-stamp-source.go
diff -u --label a/zeros3.go --label b/zeros3.go df63/zeros3.go ma828/source/zeros3.go >ma828/zstd-restart-segment-index.patch || test "$?" = 1
cp df63/zeros3.go ma828/reconstruct/
patch --batch --fuzz=0 -s -d ma828/reconstruct -p1 <ma828/zstd-restart-segment-index.patch
cmp ma828/reconstruct/zeros3.go ma828/source/zeros3.go
(cd ma828/source;go test -race -short -v -run '^(TestMA828ExactRestartLowerBounds|TestRepCodecSeekIndexIntegrity|TestDF45ProducerIdentity)$' -count=1 -timeout=160s)>ma828/raw/qualify.log 2>&1
(cd ma828/source;go test -race -short -v -run '^TestRepCodecSeekableRanges$/^(sequential|parallel)$/^text\.l19\.zst$' -count=1 -timeout=110s)>ma828/raw/qualify-ordered-ranges.log 2>&1
(cd ma828/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma828/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma828/zeros3.arm64 zeros3.go)>ma828/raw/build.log 2>&1
sha256sum df63/zeros3.go ma828/source/zeros3.go ma828/zeros3.amd64 ma828/zeros3.arm64 >ma828/raw/SHA256SUMS
