#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma752/tmp"
gofmt -w ma752/source/{zeros3.go,ma752_test.go}
(cd ma752/source;ZEROS3_PRODUCER_UPDATE=1 go test -v -run '^TestDF45ProducerIdentity$' -count=1)>ma752/raw/producer.log 2>&1
diff -u <(sed -n '/^\/\/ BEGIN rgProducerSums/,/^\/\/ END rgProducerSums/p' df63/zeros3.go) <(sed -n '/^\/\/ BEGIN rgProducerSums/,/^\/\/ END rgProducerSums/p' ma752/source/zeros3.go)>ma752/raw/producer.diff || test "$?" = 1
(cd ma752/source;go test -race -v -run '^(TestMA752GraphDigestExact|TestDF49GraphMatchesFullScan|TestDF49GraphSnapshotDelete|TestDF49GraphTransientRoots|TestDF49GraphConcurrentWrites|TestFB11SnapshotPagesAndPortableCompatibility)$' -count=1 -timeout=150s)>ma752/raw/qualify.log 2>&1
(cd ma752/source;go vet zeros3.go;CGO_ENABLED=0 go build -trimpath -o ../zeros3 zeros3.go)>ma752/raw/standalone.log 2>&1
sha256sum df63/zeros3.go ma752/source/zeros3.go ma752/zeros3 >ma752/raw/sha256
