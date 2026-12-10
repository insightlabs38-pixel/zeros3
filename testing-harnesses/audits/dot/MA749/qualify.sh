#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma749/tmp"
gofmt -w ma749/source/{zeros3.go,ma749_test.go,ma749_id_test.go}
(cd ma749/source;ZEROS3_PRODUCER_UPDATE=1 go test -v -run '^TestDF45ProducerIdentity$' -count=1)>ma749/raw/producer.log 2>&1
diff -u <(sed -n '/^\/\/ BEGIN rgProducerSums/,/^\/\/ END rgProducerSums/p' ma745/source/zeros3.go) <(sed -n '/^\/\/ BEGIN rgProducerSums/,/^\/\/ END rgProducerSums/p' ma749/source/zeros3.go)>ma749/raw/producer.diff || test "$?" = 1
(cd ma749/source;go test -race -v -run '^(TestMA749VerifiedCheckpointReach|TestMA749ProjectedIdentities|TestNamespaceCheckpointPublicationCuts|TestOrdinaryOpenUsesNamespaceCheckpoint|TestNamespaceCheckpointMatchesHistoryMultipartAndTail|TestNamespaceConcurrentConsolidation|TestNSOverlaySnapshotsAreImmutable|TestDF49GraphMatchesFullScan|TestDF49GraphConcurrentWrites|TestLayoutMatrix_HistoryRestoreAndDeleteSurviveMaintenance)$' -count=1 -timeout=170s)>ma749/raw/qualify.log 2>&1
(cd ma749/source;go vet zeros3.go;CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -o ../zeros3.amd64 zeros3.go;GOOS=linux GOARCH=arm64 go build -trimpath -o ../zeros3.arm64 zeros3.go)>ma749/raw/standalone.log 2>&1
sha256sum ma745/source/zeros3.go ma749/source/zeros3.go ma749/zeros3.{amd64,arm64} >ma749/raw/sha256
