#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
exec 9>native-stage-0329.lock;flock -w 1200 9
if [ -f ma909/recovery.exit ] && [ "$(cat ma909/recovery.exit)" = 0 ];then exit 0;fi
trap 'r=$?; echo "$r" >ma909/recovery.exit.tmp; mv ma909/recovery.exit.tmp ma909/recovery.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma909/tmp"
test "$(git hash-object ma879/pristine/zeros3.go)" = ad9afa57e2e55ac025a9e11593dc69d628a9de5d
grep -q '^--- PASS: TestDF45ProducerIdentity' ma909/raw/qualify.log
grep -q '^--- PASS: TestDF64SpanDescriptor' ma909/raw/qualify.log
test -s ma909/df64-carv2-owned-index.patch
cp ma879/pristine/zeros3.go ma909/reconstruct/zeros3.go
patch --batch --fuzz=0 -s -d ma909/reconstruct -p1 <ma909/df64-carv2-owned-index.patch
cmp ma909/reconstruct/zeros3.go ma909/source/zeros3.go
(cd ma909/source;go test -race -short -v -run '^TestMA909NativeCAROwnedIndex$' -count=1 -timeout=150s)>ma909/raw/fixture-recovery.log 2>&1
(cd ma909/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma909/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma909/zeros3.arm64 zeros3.go)>ma909/raw/build.log 2>&1
sha256sum ma879/pristine/zeros3.go ma909/source/zeros3.go ma909/zeros3.{amd64,arm64} >ma909/raw/SHA256SUMS
