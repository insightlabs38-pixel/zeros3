#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma740/tmp"
gofmt -w ma740/source/zeros3.go
(cd ma740/source;ZEROS3_PRODUCER_UPDATE=1 go test -v -run '^TestDF45ProducerIdentity$' -count=1)>ma740/raw/producer.log 2>&1
diff -u <(sed -n '/^\/\/ BEGIN rgProducerSums/,/^\/\/ END rgProducerSums/p' df63/zeros3.go) <(sed -n '/^\/\/ BEGIN rgProducerSums/,/^\/\/ END rgProducerSums/p' ma740/source/zeros3.go)>ma740/raw/producer.diff || test "$?" = 1
(cd ma740/source;go test -race -v -run '^(TestDF49GraphMatchesFullScan|TestDF49GraphConcurrentWrites|TestVerify_CleanStoreOK|TestDF55DeepVerifyFewGetsAndExact|TestLayoutMatrix_HistoryRestoreAndDeleteSurviveMaintenance|TestP4DeepVerifyParallelEqualsSerial|TestMultipart_DeepVerifyAfterCompletion|TestNamespaceCheckpointMatchesHistoryMultipartAndTail)$' -count=1 -timeout=150s)>ma740/raw/qualify.log 2>&1
(cd ma740/source;go vet zeros3.go;go build -trimpath -o ../zeros3 zeros3.go)>ma740/raw/standalone.log 2>&1
sha256sum df63/zeros3.go ma740/source/zeros3.go ma740/zeros3 >ma740/raw/sha256
