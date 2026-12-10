#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 600 9
if [ -f ma827/qualify.exit ] && [ "$(cat ma827/qualify.exit)" = 0 ];then exit 0;fi
trap 'rc=$?; printf "%s\n" "$rc" >ma827/qualify.exit.tmp;mv -f ma827/qualify.exit.tmp ma827/qualify.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma827/tmp"
export MA812_MIXED="$PWD/ma804/source/testing-harnesses/testdata/b2-seek"
test "$(cat ma818/qualify.exit)" = 0
test "$(cat ma824/run.exit)" = 0
gofmt -w ma827/source/zeros3.go
cp ma827/source/zeros3.go ma827/tmp/source-before.go
(cd ma827/source;ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=95s)>ma827/raw/producer-regenerate.log 2>&1
for t in ma827/tmp/source-before.go ma827/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma827/tmp/no-stamp-"$f".go;done
cmp ma827/tmp/no-stamp-tmp.go ma827/tmp/no-stamp-source.go
diff -u --label a/zeros3.go --label b/zeros3.go ma818/source/zeros3.go ma827/source/zeros3.go >ma827/bounded-read-ahead-after-ma818.patch || test "$?" = 1
cp ma818/source/zeros3.go ma827/reconstruct/
patch --batch --fuzz=0 -s -d ma827/reconstruct -p1 <ma827/bounded-read-ahead-after-ma818.patch
cmp ma827/reconstruct/zeros3.go ma827/source/zeros3.go
diff -u --label a/zeros3.go --label b/zeros3.go df63/zeros3.go ma827/source/zeros3.go >ma827/df63-zstd-bounded-read-ahead.patch || test "$?" = 1
cp df63/zeros3.go ma827/reconstruct/
patch --batch --fuzz=0 -s -d ma827/reconstruct -p1 <ma827/df63-zstd-bounded-read-ahead.patch
cmp ma827/reconstruct/zeros3.go ma827/source/zeros3.go
(cd ma827/source;go test -race -short -v -run '^(TestMA812ModelScopeMixedFrames|TestZstdReachTableIsProven|TestRepCodecSeekIndexIntegrity|TestAuthoritySeekableCodecReplay|TestDF45ProducerIdentity)$' -count=1 -timeout=240s)>ma827/raw/qualify.log 2>&1
(cd ma827/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma827/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma827/zeros3.arm64 zeros3.go)>ma827/raw/build.log 2>&1
sha256sum df63/zeros3.go ma818/source/zeros3.go ma827/source/zeros3.go ma827/zeros3.amd64 ma827/zeros3.arm64 >ma827/raw/SHA256SUMS
