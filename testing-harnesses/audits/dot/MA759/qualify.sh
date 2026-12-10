#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma759/tmp"
gofmt -w ma759/source/{zeros3.go,ma759_test.go}
(cd ma759/source;ZEROS3_PRODUCER_UPDATE=1 go test -v -run '^TestDF45ProducerIdentity$' -count=1)>ma759/raw/producer.log 2>&1
diff -u <(sed -n '/^\/\/ BEGIN rgProducerSums/,/^\/\/ END rgProducerSums/p' ma754/source/zeros3.go) <(sed -n '/^\/\/ BEGIN rgProducerSums/,/^\/\/ END rgProducerSums/p' ma759/source/zeros3.go)>ma759/raw/producer.diff || test "$?" = 1
(cd ma759/source;go test -race -v -run '^(TestMA759EmptyAndNonemptyPagedCapacity|TestFB11SnapshotPageIndexGolden|TestFB11SnapshotPagesAndPortableCompatibility|TestFB11SnapshotPageSweepRandomized|TestDF49GraphSnapshotDelete|TestDF49GraphMatchesFullScan)$' -count=1 -timeout=160s)>ma759/raw/qualify.log 2>&1
(cd ma759/source;go vet zeros3.go;CGO_ENABLED=0 go build -trimpath -o ../zeros3 zeros3.go)>ma759/raw/standalone.log 2>&1
sha256sum ma754/source/zeros3.go ma759/source/zeros3.go ma759/zeros3 >ma759/raw/sha256
