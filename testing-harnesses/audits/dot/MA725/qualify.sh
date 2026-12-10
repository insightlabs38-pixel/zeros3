#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma725/tmp"
gofmt -w ma725/source/zeros3.go
(cd ma725/source;ZEROS3_PRODUCER_UPDATE=1 go test -v -run '^TestDF45ProducerIdentity$' -count=1)>ma725/raw/producer.log 2>&1
diff -u <(sed -n '/^\/\/ BEGIN rgProducerSums/,/^\/\/ END rgProducerSums/p' df62/zeros3.go) <(sed -n '/^\/\/ BEGIN rgProducerSums/,/^\/\/ END rgProducerSums/p' ma725/source/zeros3.go)>ma725/raw/producer.diff || test "$?" = 1
(cd ma725/source;go test -race -v -run '^(TestDF45ProducerIdentity|TestNSOverlayMatchesMap|TestNSOverlaySnapshotsAreImmutable|TestNamespaceGenerationAgainstModel|TestNamespaceConcurrentConsolidation|TestNamespaceCheckpointMatchesHistoryMultipartAndTail|TestOrdinaryOpenUsesNamespaceCheckpoint)$' -count=1 -timeout=100s)>ma725/raw/qualify.log 2>&1
(cd ma725/source;go vet zeros3.go;go build -trimpath -o ../zeros3 zeros3.go)>ma725/raw/standalone.log 2>&1
sha256sum df62/zeros3.go ma725/source/zeros3.go ma725/zeros3 >ma725/raw/sha256
