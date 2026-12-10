#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma767/tmp"
gofmt -w ma767/qual/{zeros3.go,ma767_qual_test.go}
sum=$(go run tools/rg_source_digest.go -- ma767/qual/zeros3.go)
test "${#sum}" -eq 64
sed -i -E "s/^const rgProducerSource = \"[0-9a-f]*\"/const rgProducerSource = \"$sum\"/" ma767/qual/zeros3.go
grep -Fx "const rgProducerSource = \"$sum\"" ma767/qual/zeros3.go >ma767/raw/producer.log
diff -u --label a/zeros3.go --label b/zeros3.go ma754/source/zeros3.go ma767/qual/zeros3.go >ma767/paged-publish-after-ma754.patch || test "$?" = 1
(cd ma767/qual;go test -race -short -v -run '^(TestMA767NativePublicationFallback|TestFB11SnapshotPageIndexGolden|TestFB11SnapshotPagesAndPortableCompatibility|TestFB11SnapshotPageSweepRandomized|TestFB02_SnapshotSessionRestoreDecodesOnce|TestDF45ProducerIdentity)$' -count=1 -timeout=180s)>ma767/raw/qualify.log 2>&1
