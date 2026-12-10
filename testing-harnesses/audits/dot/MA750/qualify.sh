#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma750/tmp"
gofmt -w ma750/source/{zeros3.go,ma750_test.go}
(cd ma750/source;ZEROS3_PRODUCER_UPDATE=1 go test -v -run '^TestDF45ProducerIdentity$' -count=1)>ma750/raw/producer.log 2>&1
diff -u <(sed -n '/^\/\/ BEGIN rgProducerSums/,/^\/\/ END rgProducerSums/p' df63/zeros3.go) <(sed -n '/^\/\/ BEGIN rgProducerSums/,/^\/\/ END rgProducerSums/p' ma750/source/zeros3.go)>ma750/raw/producer.diff || test "$?" = 1
(cd ma750/source;go test -race -v -run '^(TestMA750GraphCanonicalRootIdentity|TestDF49GraphSnapshotDelete|TestDF49GraphMatchesFullScan|TestDF49GraphTransientRoots|TestDF49GraphConcurrentWrites)$' -count=1 -timeout=130s)>ma750/raw/qualify.log 2>&1
(cd ma750/source;go vet zeros3.go;CGO_ENABLED=0 go build -trimpath -o ../zeros3 zeros3.go)>ma750/raw/standalone.log 2>&1
sha256sum df63/zeros3.go ma750/source/zeros3.go ma750/zeros3 >ma750/raw/sha256
