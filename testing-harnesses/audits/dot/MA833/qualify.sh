#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock
flock -w 600 9
if [ -f ma833/qualify.exit ] && [ "$(cat ma833/qualify.exit)" = 0 ];then exit 0;fi
trap 'rc=$?; printf "%s\n" "$rc" >ma833/qualify.exit.tmp;mv -f ma833/qualify.exit.tmp ma833/qualify.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma833/tmp"
test "$(cat ma832/run.exit)" = 0
test "$(cat ma829/qualify.exit)" = 0
gofmt -w ma833/source/{zeros3.go,ma833_test.go}
cp ma833/source/zeros3.go ma833/tmp/source-before.go
(cd ma833/source;ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=95s)>ma833/raw/producer-regenerate.log 2>&1
for t in ma833/tmp/source-before.go ma833/source/zeros3.go;do f="$(basename "$(dirname "$t")")";sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' "$t" >ma833/tmp/no-stamp-"$f".go;done
cmp ma833/tmp/no-stamp-tmp.go ma833/tmp/no-stamp-source.go
diff -u --label a/zeros3.go --label b/zeros3.go ma829/source/zeros3.go ma833/source/zeros3.go >ma833/git-leaf-scratch-after-ma829.patch || test "$?" = 1
cp ma829/source/zeros3.go ma833/reconstruct/
patch --batch --fuzz=0 -s -d ma833/reconstruct -p1 <ma833/git-leaf-scratch-after-ma829.patch
cmp ma833/reconstruct/zeros3.go ma833/source/zeros3.go
diff -u --label a/zeros3.go --label b/zeros3.go df63/zeros3.go ma833/source/zeros3.go >ma833/df63-git-reuse-and-leaf-scratch.patch || test "$?" = 1
cp df63/zeros3.go ma833/reconstruct/
patch --batch --fuzz=0 -s -d ma833/reconstruct -p1 <ma833/df63-git-reuse-and-leaf-scratch.patch
cmp ma833/reconstruct/zeros3.go ma833/source/zeros3.go
(cd ma833/source;go test -race -short -v -run '^(TestMA833GitLeafPackIDAndPayloadParity|TestMA833ApplyIntoKeepsEmptySemantics|TestRepGitProductionPackAndIdx|TestDF45ProducerIdentity)$' -count=1 -timeout=170s)>ma833/raw/qualify.log 2>&1
(cd ma833/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma833/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma833/zeros3.arm64 zeros3.go)>ma833/raw/build.log 2>&1
sha256sum df63/zeros3.go ma829/source/zeros3.go ma833/source/zeros3.go ma833/zeros3.amd64 ma833/zeros3.arm64 >ma833/raw/SHA256SUMS
