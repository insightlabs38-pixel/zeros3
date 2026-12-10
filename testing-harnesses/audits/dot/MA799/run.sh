#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma799/run.exit.tmp; mv -f ma799/run.exit.tmp ma799/run.exit' EXIT
for i in 787 793 796; do test "$(cat ma$i/qualify.exit)" = 0; done
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma799/tmp"
test "$(sha256sum df63/zeros3.go | awk '{print $1}')" = e137843626b324328c956f558a4ed58688935976419c7b8b9aba12062610bc8d
diff -u --label a/zeros3.go --label b/zeros3.go df63/zeros3.go ma796/qual/zeros3.go >ma799/df63-sst-payload-proof.patch || test "$?" = 1
cp df63/zeros3.go ma799/reconstruct/zeros3.go
patch --batch --fuzz=0 -s -d ma799/reconstruct -p1 <ma799/df63-sst-payload-proof.patch
cmp ma799/reconstruct/zeros3.go ma796/qual/zeros3.go
if [ ! -f ma796/qual/testing-harnesses/z3/lz4z3/testdata/MANIFEST.json ]; then
 tar -xzf df63.tar.gz --strip-components=1 -C ma796/qual zeros3-ed7845dbe22cbea82ff60203d6208f77333a4e24/testing-harnesses/z3/lz4z3/testdata
fi
(cd ma796/qual;go test -race -short -v -run '^(TestMA796HistoryHintPreservesNeededStorage|TestMA793NativeSSTZstdScratch|TestHardLZ4MatchesPinnedProducerOutput|TestB10SSTKindRanges|TestRepParquetParallelReplayIsExact|TestDF45ProducerIdentity)$' -count=1 -timeout=195s)>ma799/raw/qualify.log 2>&1
(cd ma796/qual;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../../ma799/zeros3.amd64 zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../../ma799/zeros3.arm64 zeros3.go)>ma799/raw/build.log 2>&1
sha256sum df63/zeros3.go ma796/qual/zeros3.go ma799/zeros3.amd64 ma799/zeros3.arm64 >ma799/raw/SHA256SUMS
