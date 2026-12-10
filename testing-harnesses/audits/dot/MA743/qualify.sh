#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma743/tmp"
gofmt -w ma743/source/{zeros3.go,ma743_test.go}
(cd ma743/source;ZEROS3_PRODUCER_UPDATE=1 go test -v -run '^TestDF45ProducerIdentity$' -count=1)>ma743/raw/producer.log 2>&1
diff -u <(sed -n '/^\/\/ BEGIN rgProducerSums/,/^\/\/ END rgProducerSums/p' df63/zeros3.go) <(sed -n '/^\/\/ BEGIN rgProducerSums/,/^\/\/ END rgProducerSums/p' ma743/source/zeros3.go)>ma743/raw/producer.diff || test "$?" = 1
(cd ma743/source;go test -race -v -run '^(TestMA743HistoryVersionIDOwnership|TestNamespaceCheckpointCompactHistoryAndLegacyFallback|TestNamespaceCheckpointMatchesHistoryMultipartAndTail|TestNamespaceGenerationAgainstModel|TestNSOverlaySnapshotsAreImmutable|TestNamespaceConcurrentConsolidation|TestLayoutMatrix_HistoryRestoreAndDeleteSurviveMaintenance)$' -count=1 -timeout=140s)>ma743/raw/qualify.log 2>&1
(cd ma743/source;go vet zeros3.go;go build -trimpath -o ../zeros3 zeros3.go)>ma743/raw/standalone.log 2>&1
sha256sum df63/zeros3.go ma743/source/zeros3.go ma743/zeros3 >ma743/raw/sha256
