#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma778/run.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma778/tmp"
for f in ma766/qualify-verified.exit ma771/qualify.exit ma775/qualify.exit; do
 test "$(cat "$f")" = 0 || { printf 'unqualified: %s\n' "$f" >ma778/raw/gate.log; exit 1; }
done
python ma778/compose.py
for i in 766 771 775; do cp "ma$i/qual/ma${i}_qual_test.go" ma778/source/; done
gofmt -w ma778/source/{zeros3.go,ma766_qual_test.go,ma771_qual_test.go,ma775_qual_test.go}
sum=$(go run tools/rg_source_digest.go -- ma778/source/zeros3.go)
test "${#sum}" -eq 64
sed -i -E "s/^const rgProducerSource = \"[0-9a-f]*\"/const rgProducerSource = \"$sum\"/" ma778/source/zeros3.go
grep -Fx "const rgProducerSource = \"$sum\"" ma778/source/zeros3.go >ma778/raw/producer.log
diff -u --label a/zeros3.go --label b/zeros3.go ma764/source/zeros3.go ma778/source/zeros3.go >ma778/owned-metadata-after-ma764.patch || test "$?" = 1
mkdir -p ma778/reconstruct
cp ma764/source/zeros3.go ma778/reconstruct/
patch --batch --fuzz=0 -s -d ma778/reconstruct -p1 <ma778/owned-metadata-after-ma764.patch
cmp ma778/reconstruct/zeros3.go ma778/source/zeros3.go
(cd ma778/source;go test -race -short -v -run '^(TestMA766PagedReadWrapperParity|TestMA771OwnedKeysAcrossGrowth|TestMA775ArchiveRepeatedVerification|TestFB09MetadataPagesMatchCheckpoint|TestFB09MetadataPageCanonicalOrderAndLimit|TestFB11SnapshotPageIndexGolden|TestFB11SnapshotPagesAndPortableCompatibility|TestFB11SnapshotPageSweepRandomized|TestDF49GraphSnapshotDelete|TestFB02_SnapshotSessionRestoreDecodesOnce|TestNamespaceCheckpointMatchesHistoryMultipartAndTail|TestDF45ProducerIdentity)$' -count=1 -timeout=190s)>ma778/raw/qualify.log 2>&1
(cd ma778/source;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../zeros3.amd64 zeros3.go; CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -o ../zeros3.arm64 zeros3.go)>ma778/raw/build.log 2>&1
sha256sum ma764/source/zeros3.go ma778/source/zeros3.go ma778/zeros3.amd64 ma778/zeros3.arm64 >ma778/raw/sha256
