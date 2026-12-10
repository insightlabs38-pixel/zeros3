#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma787/qualify.exit.tmp; mv -f ma787/qualify.exit.tmp ma787/qualify.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma787/tmp"
gofmt -w ma787/qual/{zeros3.go,ma787_qual_test.go}
(cd ma787/qual;ZEROS3_PRODUCER_UPDATE=1 go test -short -v -run '^TestDF45ProducerIdentity$' -count=1)>ma787/raw/producer.log 2>&1
diff -u <(sed -n '/^\/\/ BEGIN rgProducerSums/,/^\/\/ END rgProducerSums/p' df63/zeros3.go) <(sed -n '/^\/\/ BEGIN rgProducerSums/,/^\/\/ END rgProducerSums/p' ma787/qual/zeros3.go)>ma787/raw/producer.diff || test "$?" = 1
diff -u --label a/zeros3.go --label b/zeros3.go df63/zeros3.go ma787/qual/zeros3.go >ma787/sst-lz4-payload-only.patch || test "$?" = 1
(cd ma787/qual;go test -race -short -v -run '^(TestMA787NativeTablePayload|TestHardLZ4MatchesPinnedProducerOutput|TestB10SSTKindRanges|TestDF45ProducerIdentity)$' -count=1 -timeout=185s)>ma787/raw/qualify.log 2>&1
