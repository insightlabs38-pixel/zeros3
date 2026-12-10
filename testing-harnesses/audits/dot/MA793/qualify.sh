#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma793/qualify.exit.tmp; mv -f ma793/qualify.exit.tmp ma793/qualify.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma793/tmp"
gofmt -w ma793/qual/{zeros3.go,ma793_qual_test.go}
(cd ma793/qual;ZEROS3_PRODUCER_UPDATE=1 go test -short -v -run '^TestDF45ProducerIdentity$' -count=1)>ma793/raw/producer.log 2>&1
diff -u <(sed -n '/^\/\/ BEGIN rgProducerSums/,/^\/\/ END rgProducerSums/p' ma787/qual/zeros3.go) <(sed -n '/^\/\/ BEGIN rgProducerSums/,/^\/\/ END rgProducerSums/p' ma793/qual/zeros3.go)>ma793/raw/producer.diff || test "$?" = 1
diff -u --label a/zeros3.go --label b/zeros3.go ma787/qual/zeros3.go ma793/qual/zeros3.go >ma793/sst-zstd-explicit-read-after-ma787.patch || test "$?" = 1
(cd ma793/qual;go test -race -short -v -run '^(TestMA793NativeSSTZstdScratch|TestB10SSTKindRanges|TestDF45ProducerIdentity)$' -count=1 -timeout=185s)>ma793/raw/qualify.log 2>&1
