#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
base="${1:?choose exact closed source pin directory}"
test "$base" = df63 || test "$base" = df64
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma764/tmp"
cp "$base"/*.go "$base/go.mod" ma764/source/
cp ma754/source/testdata/fb11/snapshot-index.hex ma764/source/testdata/fb11/
test "$(git hash-object ma764/source/testdata/fb11/snapshot-index.hex)" = 197430559abffa4ace07084d7336e7144c4f5a41
for n in 750 752 754 759 760; do
 test "$(cat ma$n/run.exit)" = 0
 cp ma$n/source/ma${n}_test.go ma764/source/
done
python ma764/compose.py "$base"
gofmt -w ma764/source/{zeros3.go,ma75*_test.go,ma760_test.go}
(cd ma764/source;ZEROS3_PRODUCER_UPDATE=1 go test -v -run '^TestDF45ProducerIdentity$' -count=1)>ma764/raw/producer.log 2>&1
diff -u <(sed -n '/^\/\/ BEGIN rgProducerSums/,/^\/\/ END rgProducerSums/p' "$base"/zeros3.go) <(sed -n '/^\/\/ BEGIN rgProducerSums/,/^\/\/ END rgProducerSums/p' ma764/source/zeros3.go)>ma764/raw/producer.diff || test "$?" = 1
(cd ma764/source;go test -race -v -run '^(TestMA750GraphCanonicalRootIdentity|TestMA752GraphDigestExact|TestMA754PortableDigest|TestMA759EmptyAndNonemptyPagedCapacity|TestMA760OwnedScratchPages|TestFB11SnapshotPageIndexGolden|TestFB11SnapshotPagesAndPortableCompatibility|TestFB11SnapshotPageSweepRandomized|TestDF49GraphMatchesFullScan|TestDF49GraphSnapshotDelete|TestDF49GraphTransientRoots|TestDF49GraphConcurrentWrites)$' -count=1 -timeout=170s)>ma764/raw/qualify.log 2>&1
(cd ma764/source;go vet zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../zeros3.amd64 zeros3.go;GOOS=linux GOARCH=arm64 go build -trimpath -o ../zeros3.arm64 zeros3.go)>ma764/raw/standalone.log 2>&1
sha256sum "$base"/zeros3.go ma764/source/zeros3.go ma764/zeros3.{amd64,arm64} >ma764/raw/sha256
