#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."
if [[ ! -f ma3390/run.exit ]];then
    env AUDIT_PINNED_OWNER=df104-105 bash run-tools/qualify-df103.sh ma3390 bulk-request-digest-no-hex '^(TestMA3390BulkWriter|TestBulkFraming_(RejectsMalformedFrames|BoundaryBatchesParse)|TestBulkNegotiate_MatchesV1ForEveryPhysicalState|TestBulkSync_UsesBulkAndMatchesV1Stats|TestBulkReplicate_NewToNewUsesBulkAndCollapsesRequests|TestBulkRestore_UsesBulkAcrossServers|TestDF45ProducerIdentity)$' 8 1
fi
d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 7200 9
. ./run-tools/run_phase.sh
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOFLAGS="-p=1 -buildvcs=false" GOMAXPROCS=2
# Runtime recovery deliberately omits derived source trees. Rebuild the
# exact engine with its sealed patch if only pricing is left.
if [[ ! -e ma3390/src/zeros3.go ]]; then
    mkdir -p ma3390/src
    for f in "$PWD"/ma3382/upstream/{go.mod,zeros3*_test.go};do ln -sfn "$f" ma3390/src/;done
    cp ma3382/upstream/zeros3.go ma3390/src/zeros3.go
    patch --batch --fuzz=0 --quiet ma3390/src/zeros3.go <ma3390/sealed-df104-105-bulk-request-digest-no-hex.patch
    cp ma3390/ma3390_test.go ma3390/src/audit_clean_current_test.go
    gofmt -w ma3390/src/audit_clean_current_test.go
fi
test "$(git hash-object ma3390/src/zeros3.go)" = "$(cat ma3390/raw/engine.blob)"
cd ma3390/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go audit_clean_current_test.go);$GOMAXPROCS"
run_phase bench ../raw/bench.log go test -run '^$' -bench '^BenchmarkMA3390Write$' -benchmem -benchtime=75ms -count=6 -timeout=200s
printf '0\n' >../pricing.exit
