#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma745/tmp"
python ma745/compose.py
gofmt -w ma745/source/{zeros3.go,ma727_test.go,ma743_test.go}
(cd ma745/source;ZEROS3_PRODUCER_UPDATE=1 go test -v -run '^TestDF45ProducerIdentity$' -count=1)>ma745/raw/producer.log 2>&1
diff -u <(sed -n '/^\/\/ BEGIN rgProducerSums/,/^\/\/ END rgProducerSums/p' df63/zeros3.go) <(sed -n '/^\/\/ BEGIN rgProducerSums/,/^\/\/ END rgProducerSums/p' ma745/source/zeros3.go)>ma745/raw/producer.diff || test "$?" = 1
(cd ma745/source;go test -race -v -run '^(TestMA727Composition|TestMA743HistoryVersionIDOwnership|TestNSOverlaySnapshotsAreImmutable|TestNamespaceGenerationAgainstModel|TestNamespaceConcurrentConsolidation|TestNamespaceCheckpointCompactHistoryAndLegacyFallback|TestListSmallPagesOverLargeOverlay|TestDF49GraphMatchesFullScan|TestDF49GraphConcurrentWrites|TestDF55DeepVerifyFewGetsAndExact|TestLayoutMatrix_HistoryRestoreAndDeleteSurviveMaintenance|TestP4DeepVerifyParallelEqualsSerial)$' -count=1 -timeout=160s)>ma745/raw/qualify.log 2>&1
(cd ma745/source;go vet zeros3.go;GOOS=linux GOARCH=amd64 go build -trimpath -o ../zeros3.amd64 zeros3.go;GOOS=linux GOARCH=arm64 go build -trimpath -o ../zeros3.arm64 zeros3.go)>ma745/raw/standalone.log 2>&1
file ma745/zeros3.{amd64,arm64} >ma745/raw/architecture
sha256sum df63/zeros3.go ma745/source/zeros3.go ma745/zeros3.amd64 ma745/zeros3.arm64 >ma745/raw/sha256
