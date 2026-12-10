#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 600 9
if [ -f ma829/qualify.exit ] && [ "$(cat ma829/qualify.exit)" = 0 ];then exit 0;fi
trap 'rc=$?; printf "%s\n" "$rc" >ma829/qualify.exit.tmp;mv -f ma829/qualify.exit.tmp ma829/qualify.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma829/tmp"
test "$(cat ma826/run.exit)" = 0
if [ ! -f ma820/source/testing-harnesses/testdata/i1c-git/lab-git.json ];then
 tar -xzf df63.tar.gz --strip-components=1 -C ma820/source zeros3-ed7845dbe22cbea82ff60203d6208f77333a4e24/testing-harnesses/testdata/i1c-git
fi
gofmt -w ma829/source/{zeros3.go,ma829_test.go}
cp ma829/source/zeros3.go ma829/tmp/source-before.go
(cd ma829/source;ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=95s)>ma829/raw/producer-regenerate.log 2>&1
for t in ma829/tmp/source-before.go ma829/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma829/tmp/no-stamp-"$f".go;done
cmp ma829/tmp/no-stamp-tmp.go ma829/tmp/no-stamp-source.go
diff -u --label a/zeros3.go --label b/zeros3.go df63/zeros3.go ma829/source/zeros3.go >ma829/git-reuse-flate-decoder.patch || test "$?" = 1
cp df63/zeros3.go ma829/reconstruct/
patch --batch --fuzz=0 -s -d ma829/reconstruct -p1 <ma829/git-reuse-flate-decoder.patch
cmp ma829/reconstruct/zeros3.go ma829/source/zeros3.go
(cd ma829/source;go test -race -short -v -run '^(TestMA829GitInflaterExactExtents|TestMA829GitConcurrentNormalReplay|TestRepGitProductionPackAndIdx|TestDF45ProducerIdentity)$' -count=1 -timeout=190s)>ma829/raw/qualify.log 2>&1
(cd ma829/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma829/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma829/zeros3.arm64 zeros3.go)>ma829/raw/build.log 2>&1
sha256sum df63/zeros3.go ma829/source/zeros3.go ma829/zeros3.amd64 ma829/zeros3.arm64 >ma829/raw/SHA256SUMS
