#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma812/qualify.exit.tmp; mv -f ma812/qualify.exit.tmp ma812/qualify.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma812/tmp"
export MA812_MIXED="$PWD/ma804/source/testing-harnesses/testdata/b2-seek"
test "$(cat ma811/repeat.exit)" = 0
gofmt -w ma812/source/{zeros3.go,ma812_test.go}
cp ma812/source/zeros3.go ma812/tmp/source-before.go
(cd ma812/source;ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=95s)>ma812/raw/producer-regenerate.log 2>&1
sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' ma812/tmp/source-before.go >ma812/tmp/source-before-nostamp.go
sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' ma812/source/zeros3.go >ma812/tmp/source-after-nostamp.go
cmp ma812/tmp/source-before-nostamp.go ma812/tmp/source-after-nostamp.go
diff -u --label a/zeros3.go --label b/zeros3.go df63/zeros3.go ma812/source/zeros3.go >ma812/native-selective-model-setup.patch || test "$?" = 1
cp df63/zeros3.go ma812/reconstruct/
patch --batch --fuzz=0 -s -d ma812/reconstruct -p1 <ma812/native-selective-model-setup.patch
cmp ma812/reconstruct/zeros3.go ma812/source/zeros3.go
(cd ma812/source;go test -race -short -v -run '^(TestMA812ModelScopeMixedFrames|TestZstdReachTableIsProven|TestRepCodecSeekIndexIntegrity|TestDF45ProducerIdentity)$' -count=1 -timeout=225s)>ma812/raw/qualify.log 2>&1
(cd ma812/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma812/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma812/zeros3.arm64 zeros3.go)>ma812/raw/build.log 2>&1
sha256sum df63/zeros3.go ma812/source/zeros3.go ma812/zeros3.amd64 ma812/zeros3.arm64 >ma812/raw/SHA256SUMS
