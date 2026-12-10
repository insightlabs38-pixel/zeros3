#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma754/tmp"
gofmt -w ma754/source/{zeros3.go,ma754_test.go}
(cd ma754/source;ZEROS3_PRODUCER_UPDATE=1 go test -v -run '^TestDF45ProducerIdentity$' -count=1)>ma754/raw/producer.log 2>&1
diff -u <(sed -n '/^\/\/ BEGIN rgProducerSums/,/^\/\/ END rgProducerSums/p' df63/zeros3.go) <(sed -n '/^\/\/ BEGIN rgProducerSums/,/^\/\/ END rgProducerSums/p' ma754/source/zeros3.go)>ma754/raw/producer.diff || test "$?" = 1
(cd ma754/source;go test -race -v -run '^(TestMA754PortableDigest|TestFB11SnapshotPageIndexGolden|TestFB11SnapshotPagesAndPortableCompatibility|TestFB11SnapshotPageSweepRandomized|TestDF49GraphSnapshotDelete|TestDF49GraphMatchesFullScan|TestLayoutMatrix_HistoryRestoreAndDeleteSurviveMaintenance)$' -count=1 -timeout=170s)>ma754/raw/qualify.log 2>&1
(cd ma754/source;go vet zeros3.go;CGO_ENABLED=0 go build -trimpath -o ../zeros3 zeros3.go)>ma754/raw/standalone.log 2>&1
sha256sum df63/zeros3.go ma754/source/zeros3.go ma754/zeros3 >ma754/raw/sha256
