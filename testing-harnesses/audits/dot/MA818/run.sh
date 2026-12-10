#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma818/qualify.exit.tmp; mv -f ma818/qualify.exit.tmp ma818/qualify.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma818/tmp"
export MA812_MIXED="$PWD/ma804/source/testing-harnesses/testdata/b2-seek"
test "$(cat ma809/producer-refresh.exit)" = 0
test "$(cat ma812/qualify.exit)" = 0
cp ma812/source/ma812_test.go ma818/source/
cp ma806/source/ma806_test.go ma818/source/
python3 ma818/assemble.py
gofmt -w ma818/source/{zeros3.go,ma812_test.go,ma806_test.go}
cp ma818/source/zeros3.go ma818/tmp/source-before.go
(cd ma818/source;ZEROS3_PRODUCER_UPDATE=1 go test -race -short -v -run '^TestDF45ProducerIdentity$' -count=1 -timeout=95s)>ma818/raw/producer-regenerate.log 2>&1
sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' ma818/tmp/source-before.go >ma818/tmp/source-before-nostamp.go
sed '/^\/\/ BEGIN rgProducerSource$/,/^\/\/ END rgProducerSource$/d' ma818/source/zeros3.go >ma818/tmp/source-after-nostamp.go
cmp ma818/tmp/source-before-nostamp.go ma818/tmp/source-after-nostamp.go
diff -u --label a/zeros3.go --label b/zeros3.go df63/zeros3.go ma818/source/zeros3.go >ma818/df63-native-zstd-seek.patch || test "$?" = 1
cp df63/zeros3.go ma818/reconstruct/
patch --batch --fuzz=0 -s -d ma818/reconstruct -p1 <ma818/df63-native-zstd-seek.patch
cmp ma818/reconstruct/zeros3.go ma818/source/zeros3.go
(cd ma818/source;go test -race -short -v -run '^(TestMA806BoundedRingMatchesNativeWalk|TestMA812ModelScopeMixedFrames|TestRepCodecSeekIndexIntegrity|TestAuthoritySeekableCodecReplay|TestDF45ProducerIdentity)$' -count=1 -timeout=240s)>ma818/raw/qualify.log 2>&1
(cd ma818/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma818/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma818/zeros3.arm64 zeros3.go)>ma818/raw/build.log 2>&1
sha256sum df63/zeros3.go ma818/source/zeros3.go ma818/zeros3.amd64 ma818/zeros3.arm64 >ma818/raw/SHA256SUMS
