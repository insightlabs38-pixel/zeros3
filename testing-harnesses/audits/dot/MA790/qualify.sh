#!/usr/bin/env bash
set -euo pipefail
cd "$(dirname "$0")/..";d=$(dirname "$PWD")
trap 'rc=$?; printf "%s\n" "$rc" >ma790/qualify.exit.tmp; mv -f ma790/qualify.exit.tmp ma790/qualify.exit' EXIT
export PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=2400MiB GOFLAGS="-p=1 -buildvcs=false" GOTOOLCHAIN=local GOCACHE="$d/cache" TMPDIR="$PWD/ma790/tmp"
gofmt -w ma790/qual/{zeros3.go,ma790_qual_test.go}
sum=$(go run tools/rg_source_digest.go -- ma790/qual/zeros3.go)
test "${#sum}" -eq 64
sed -i -E "s/^const rgProducerSource = \"[0-9a-f]*\"/const rgProducerSource = \"$sum\"/" ma790/qual/zeros3.go
grep -Fx "const rgProducerSource = \"$sum\"" ma790/qual/zeros3.go >ma790/raw/producer.log
diff -u --label a/zeros3.go --label b/zeros3.go df63/zeros3.go ma790/qual/zeros3.go >ma790/size-seal-verify-scratch.patch || test "$?" = 1
(cd ma790/qual;go test -race -short -v -run '^(TestMA790SmallSealsCheckpointFree|TestDF40SealRoundTrip|TestDF40SealDamageRefuses|TestDF40ReopenReadsLittle|TestDF45ProducerIdentity)$' -count=1 -timeout=185s)>ma790/raw/qualify.log 2>&1
