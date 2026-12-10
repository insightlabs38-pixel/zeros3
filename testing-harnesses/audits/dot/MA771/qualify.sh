#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma771/tmp"
gofmt -w ma771/qual/{zeros3.go,ma771_qual_test.go}
sum=$(go run tools/rg_source_digest.go -- ma771/qual/zeros3.go)
test "${#sum}" -eq 64
sed -i -E "s/^const rgProducerSource = \"[0-9a-f]*\"/const rgProducerSource = \"$sum\"/" ma771/qual/zeros3.go
grep -Fx "const rgProducerSource = \"$sum\"" ma771/qual/zeros3.go >ma771/raw/producer.log
diff -u --label a/zeros3.go --label b/zeros3.go ma764/source/zeros3.go ma771/qual/zeros3.go >ma771/owned-page-rows-after-ma764.patch || test "$?" = 1
(cd ma771/qual;go test -race -short -v -run '^(TestMA771OwnedKeysAcrossGrowth|TestFB09MetadataPagesMatchCheckpoint|TestFB09MetadataPageCanonicalOrderAndLimit|TestFB11SnapshotPageIndexGolden|TestFB11SnapshotPagesAndPortableCompatibility|TestFB11SnapshotPageSweepRandomized|TestDF45ProducerIdentity)$' -count=1 -timeout=190s)>ma771/raw/qualify.log 2>&1
