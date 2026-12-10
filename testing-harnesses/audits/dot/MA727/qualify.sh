#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma727/tmp"
python ma727/compose.py
gofmt -w ma727/source/{zeros3.go,ma727_test.go}
(cd ma727/source;ZEROS3_PRODUCER_UPDATE=1 go test -v -run '^TestDF45ProducerIdentity$' -count=1)>ma727/raw/producer.log 2>&1
diff -u <(sed -n '/^\/\/ BEGIN rgProducerSums/,/^\/\/ END rgProducerSums/p' df63/zeros3.go) <(sed -n '/^\/\/ BEGIN rgProducerSums/,/^\/\/ END rgProducerSums/p' ma727/source/zeros3.go)>ma727/raw/producer.diff || test "$?" = 1
(cd ma727/source;go test -race -v -run '^(TestMA727Composition|TestNSOverlayMatchesMap|TestNSOverlaySnapshotsAreImmutable|TestNamespaceGenerationAgainstModel|TestNamespaceConcurrentConsolidation|TestNamespaceCheckpointMatchesHistoryMultipartAndTail|TestOrdinaryOpenUsesNamespaceCheckpoint)$' -count=1 -timeout=120s)>ma727/raw/qualify.log 2>&1
(cd ma727/source;go vet zeros3.go;go build -trimpath -o ../zeros3 zeros3.go)>ma727/raw/standalone.log 2>&1
sha256sum df63/zeros3.go ma727/source/zeros3.go ma727/zeros3 >ma727/raw/sha256
