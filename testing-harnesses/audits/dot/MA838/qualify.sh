#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 600 9
if [ -f ma838/qualify.exit ] && [ "$(cat ma838/qualify.exit)" = 0 ];then exit 0;fi
trap 'rc=$?; printf "%s\n" "$rc" >ma838/qualify.exit.tmp;mv -f ma838/qualify.exit.tmp ma838/qualify.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma838/tmp"
test "$(cat ma836/run.exit)" = 0
test "$(cat ma833/qualify.exit)" = 0
python ma838/clean.py
gofmt -w ma838/source/{zeros3.go,ma838_test.go}
cp ma838/source/zeros3.go ma838/tmp/source-before.go
(cd ma838/source;ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=95s)>ma838/raw/producer-regenerate.log 2>&1
for t in ma838/tmp/source-before.go ma838/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma838/tmp/no-stamp-"$f".go;done
cmp ma838/tmp/no-stamp-tmp.go ma838/tmp/no-stamp-source.go
diff -u --label a/zeros3.go --label b/zeros3.go ma833/source/zeros3.go ma838/source/zeros3.go >ma838/git-ref-promotion-after-ma833.patch || test "$?" = 1
cp ma833/source/zeros3.go ma838/reconstruct/
patch --batch --fuzz=0 -s -d ma838/reconstruct -p1 <ma838/git-ref-promotion-after-ma833.patch
cmp ma838/reconstruct/zeros3.go ma838/source/zeros3.go
diff -u --label a/zeros3.go --label b/zeros3.go df63/zeros3.go ma838/source/zeros3.go >ma838/df63-git-reuse-and-ref-promotion.patch || test "$?" = 1
cp df63/zeros3.go ma838/reconstruct/
patch --batch --fuzz=0 -s -d ma838/reconstruct -p1 <ma838/df63-git-reuse-and-ref-promotion.patch
cmp ma838/reconstruct/zeros3.go ma838/source/zeros3.go
(cd ma838/source;go test -race -short -v -run '^(TestMA833GitLeafPackIDAndPayloadParity|TestMA838GitMixedOwnership|TestMA833ApplyIntoKeepsEmptySemantics|TestRepGitProductionPackAndIdx|TestDF45ProducerIdentity)$' -count=1 -timeout=170s)>ma838/raw/qualify.log 2>&1
(cd ma838/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma838/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma838/zeros3.arm64 zeros3.go)>ma838/raw/build.log 2>&1
sha256sum df63/zeros3.go ma833/source/zeros3.go ma838/source/zeros3.go ma838/zeros3.amd64 ma838/zeros3.arm64 >ma838/raw/SHA256SUMS
