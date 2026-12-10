#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma806/qualify.exit.tmp; mv -f ma806/qualify.exit.tmp ma806/qualify.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma806/tmp"
test "$(cat ma805/run.exit)" = 0
test "$(sha256sum df63/zeros3.go | awk '{print $1}')" = e137843626b324328c956f558a4ed58688935976419c7b8b9aba12062610bc8d
if [ ! -f ma801/source/testing-harnesses/testdata/i1b-codecs/nested.tar ]; then
 tar -xzf df63.tar.gz --strip-components=1 -C ma801/source zeros3-ed7845dbe22cbea82ff60203d6208f77333a4e24/testing-harnesses/testdata/i1b-codecs
fi
gofmt -w ma806/source/{zeros3.go,ma806_test.go}
diff -u --label a/zeros3.go --label b/zeros3.go df63/zeros3.go ma806/source/zeros3.go >ma806/native-zstd-ring-span.patch || test "$?" = 1
cp df63/zeros3.go ma806/reconstruct/
patch --batch --fuzz=0 -s -d ma806/reconstruct -p1 <ma806/native-zstd-ring-span.patch
cmp ma806/reconstruct/zeros3.go ma806/source/zeros3.go
(cd ma806/source;go test -race -short -v -run '^(TestMA806BoundedRingMatchesNativeWalk|TestMA806NativeSeekHeldOutSpans|TestZstdReachTableIsProven|TestRepCodecSeekableRanges|TestRepCodecSeekIndexIntegrity)$' -count=1 -timeout=300s)>ma806/raw/qualify.log 2>&1
(cd ma806/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma806/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma806/zeros3.arm64 zeros3.go)>ma806/raw/build.log 2>&1
sha256sum df63/zeros3.go ma806/source/zeros3.go ma806/zeros3.amd64 ma806/zeros3.arm64 >ma806/raw/SHA256SUMS
