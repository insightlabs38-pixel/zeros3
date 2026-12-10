#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma760/tmp"
gofmt -w ma760/source/{zeros3.go,ma760_test.go}
(cd ma760/source;ZEROS3_PRODUCER_UPDATE=1 go test -v -run '^TestDF45ProducerIdentity$' -count=1)>ma760/raw/producer.log 2>&1
diff -u <(sed -n '/^\/\/ BEGIN rgProducerSums/,/^\/\/ END rgProducerSums/p' ma754/source/zeros3.go) <(sed -n '/^\/\/ BEGIN rgProducerSums/,/^\/\/ END rgProducerSums/p' ma760/source/zeros3.go)>ma760/raw/producer.diff || test "$?" = 1
(cd ma760/source;go test -race -v -run '^(TestMA760OwnedScratchPages|TestFB11SnapshotPageIndexGolden|TestFB11SnapshotPagesAndPortableCompatibility|TestFB11SnapshotPageSweepRandomized|TestDF49GraphSnapshotDelete|TestDF49GraphMatchesFullScan)$' -count=1 -timeout=150s)>ma760/raw/qualify.log 2>&1
(cd ma760/source;go vet zeros3.go;CGO_ENABLED=0 go build -trimpath -o ../zeros3 zeros3.go)>ma760/raw/standalone.log 2>&1
sha256sum ma754/source/zeros3.go ma760/source/zeros3.go ma760/zeros3 >ma760/raw/sha256
