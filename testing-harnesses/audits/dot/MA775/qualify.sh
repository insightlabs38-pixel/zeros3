#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma775/qualify.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma775/tmp"
gofmt -w ma775/qual/{zeros3.go,ma775_qual_test.go}
sum=$(go run tools/rg_source_digest.go -- ma775/qual/zeros3.go)
test "${#sum}" -eq 64
sed -i -E "s/^const rgProducerSource = \"[0-9a-f]*\"/const rgProducerSource = \"$sum\"/" ma775/qual/zeros3.go
grep -Fx "const rgProducerSource = \"$sum\"" ma775/qual/zeros3.go >ma775/raw/producer.log
diff -u --label a/zeros3.go --label b/zeros3.go df63/zeros3.go ma775/qual/zeros3.go >ma775/archive-frame-scratch.patch || test "$?" = 1
(cd ma775/qual;go test -race -short -v -run '^(TestMA775ArchiveRepeatedVerification|TestFB09MetadataPagesMatchCheckpoint|TestFB09MetadataPageCanonicalOrderAndLimit|TestNamespaceCheckpointMatchesHistoryMultipartAndTail|TestDF45ProducerIdentity)$' -count=1 -timeout=155s)>ma775/raw/qualify.log 2>&1
