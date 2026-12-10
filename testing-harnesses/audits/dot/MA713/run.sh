#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";r="$PWD";d=$(dirname "$r")
test "$(cat ma711/raw/epoch.test.exit)" = 0
test "$(cat ma711/raw/base.test.exit)" = 0
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$r/ma713/tmp"
(cd ma713/source; ZEROS3_PRODUCER_UPDATE=1 go test -v -run '^TestDF45ProducerIdentity$' -count=1)>ma713/raw/regenerate.log 2>&1
sed -n '/^\/\/ BEGIN rgProducerSums/,/^\/\/ END rgProducerSums/p' df61/zeros3.go >ma713/raw/stock-sums.txt
sed -n '/^\/\/ BEGIN rgProducerSums/,/^\/\/ END rgProducerSums/p' ma713/source/zeros3.go >ma713/raw/candidate-sums.txt
diff -u ma713/raw/{stock,candidate}-sums.txt >ma713/raw/producer.diff || test "$?" = 1
(cd ma713/source; MA705_PATCH=1 go test -v -run '^(TestDF45ProducerIdentity|TestDF55SpaceBallastLifecycle|TestMA705SignedReserveRetry)$' -count=1)>ma713/raw/guard.log 2>&1
(cd ma713/source;go vet zeros3.go;go build -trimpath -o ../zeros3 zeros3.go)>ma713/raw/standalone.log 2>&1
sha256sum df61/zeros3.go ma713/source/zeros3.go ma713/zeros3 >ma713/raw/sha256
