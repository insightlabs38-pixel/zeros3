#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 600 9
if [ -f ma843/qualify.exit ] && [ "$(cat ma843/qualify.exit)" = 0 ];then exit 0;fi
trap 'rc=$?; printf "%s\n" "$rc" >ma843/qualify.exit.tmp;mv -f ma843/qualify.exit.tmp ma843/qualify.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma843/tmp"
test "$(cat ma840/run.exit)" = 0
test "$(cat ma838/qualify.exit)" = 0
python ma843/clean.py
gofmt -w ma843/source/{zeros3.go,ma843_test.go}
cp ma843/source/zeros3.go ma843/tmp/source-before.go
(cd ma843/source;ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=95s)>ma843/raw/producer-regenerate.log 2>&1
for t in ma843/tmp/source-before.go ma843/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma843/tmp/no-stamp-"$f".go;done
cmp ma843/tmp/no-stamp-tmp.go ma843/tmp/no-stamp-source.go
diff -u --label a/zeros3.go --label b/zeros3.go ma838/source/zeros3.go ma843/source/zeros3.go >ma843/git-single-component-borrow-after-ma838.patch || test "$?" = 1
cp ma838/source/zeros3.go ma843/reconstruct/
patch --batch --fuzz=0 -s -d ma843/reconstruct -p1 <ma843/git-single-component-borrow-after-ma838.patch
cmp ma843/reconstruct/zeros3.go ma843/source/zeros3.go
diff -u --label a/zeros3.go --label b/zeros3.go df63/zeros3.go ma843/source/zeros3.go >ma843/df63-git-reuse-and-replay-borrow.patch || test "$?" = 1
cp df63/zeros3.go ma843/reconstruct/
patch --batch --fuzz=0 -s -d ma843/reconstruct -p1 <ma843/df63-git-reuse-and-replay-borrow.patch
cmp ma843/reconstruct/zeros3.go ma843/source/zeros3.go
(cd ma843/source;go test -race -short -v -run '^(TestMA833GitLeafPackIDAndPayloadParity|TestMA838GitMixedOwnership|TestMA843GitSingleAndSplitCompressedEntry|TestMA833ApplyIntoKeepsEmptySemantics|TestRepGitProductionPackAndIdx|TestDF45ProducerIdentity)$' -count=1 -timeout=170s)>ma843/raw/qualify.log 2>&1
(cd ma843/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma843/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma843/zeros3.arm64 zeros3.go)>ma843/raw/build.log 2>&1
sha256sum df63/zeros3.go ma838/source/zeros3.go ma843/source/zeros3.go ma843/zeros3.amd64 ma843/zeros3.arm64 >ma843/raw/SHA256SUMS
