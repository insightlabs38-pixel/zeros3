#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma809/qualify.exit.tmp; mv -f ma809/qualify.exit.tmp ma809/qualify.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma809/tmp"
test "$(cat ma806/qualify.exit)" = 0
gofmt -w ma809/source/zeros3.go
diff -u --label a/zeros3.go --label b/zeros3.go ma806/source/zeros3.go ma809/source/zeros3.go >ma809/owned-history-after-ma806.patch || test "$?" = 1
cp ma806/source/zeros3.go ma809/reconstruct/
patch --batch --fuzz=0 -s -d ma809/reconstruct -p1 <ma809/owned-history-after-ma806.patch
cmp ma809/reconstruct/zeros3.go ma809/source/zeros3.go
diff -u --label a/zeros3.go --label b/zeros3.go df63/zeros3.go ma809/source/zeros3.go >ma809/df63-ring-owned-history.patch || test "$?" = 1
cp df63/zeros3.go ma809/reconstruct/
patch --batch --fuzz=0 -s -d ma809/reconstruct -p1 <ma809/df63-ring-owned-history.patch
cmp ma809/reconstruct/zeros3.go ma809/source/zeros3.go
(cd ma809/source;go test -race -short -v -run '^(TestMA806NativeSeekHeldOutSpans|TestZstdReachTableIsProven|TestRepCodecSeekIndexIntegrity|TestAuthoritySeekableCodecReplay|TestDF45ProducerIdentity)$' -count=1 -timeout=340s)>ma809/raw/qualify.log 2>&1
(cd ma809/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma809/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma809/zeros3.arm64 zeros3.go)>ma809/raw/build.log 2>&1
sha256sum df63/zeros3.go ma806/source/zeros3.go ma809/source/zeros3.go ma809/zeros3.amd64 ma809/zeros3.arm64 >ma809/raw/SHA256SUMS
