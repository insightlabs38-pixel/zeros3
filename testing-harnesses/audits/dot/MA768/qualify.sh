#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma768/tmp"
gofmt -w ma768/qual/{zeros3.go,ma768_qual_test.go}
sum=$(go run tools/rg_source_digest.go -- ma768/qual/zeros3.go)
test "${#sum}" -eq 64
sed -i -E "s/^const rgProducerSource = \"[0-9a-f]*\"/const rgProducerSource = \"$sum\"/" ma768/qual/zeros3.go
grep -Fx "const rgProducerSource = \"$sum\"" ma768/qual/zeros3.go >ma768/raw/producer.log
diff -u --label a/zeros3.go --label b/zeros3.go df63/zeros3.go ma768/qual/zeros3.go >ma768/compact-uuid-stack.patch || test "$?" = 1
(cd ma768/qual;go test -race -short -v -run '^(TestMA768SeparateVersionWire|TestDF40CompactFrames|TestDF40SealRoundTrip|TestFB01CleanJournalReopensUnchanged|TestFBJ2GroupedReplay|TestDF45ProducerIdentity)$' -count=1 -timeout=180s)>ma768/raw/qualify.log 2>&1
