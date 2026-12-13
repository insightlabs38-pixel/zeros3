#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2593/run.exit ]||exit 0
base="$PWD/ma2508/tmp/base"
test "$(git hash-object "$base/zeros3.go")" = 537af41e4a1f5121cfc9756e4c127202643f7f05
test "$(cat ma2591/run.exit)" = 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2593/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2593/src/;done
python3 ma2593/patch.py "$base/zeros3.go" ma2593/src/zeros3.go
cp ma2593/ma2593_test.go ma2591/src/ma2591_test.go ma2584/ma2584_test.go ma2593/src/
gofmt -w ma2593/src/{zeros3,ma2593_test}.go
git hash-object ma2593/src/zeros3.go >ma2593/raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2593/src/{zeros3,ma2593_test,ma2591_test,ma2584_test}.go);$GOMAXPROCS"
cd ma2593/src
run_phase focus ../raw/focus.log go test -short -v -run '^(TestMA2593DescriptorProjection|TestMA2593DescriptorWire|TestAuthorityNativeClosureTransferAndInterruption|TestAuthoritySyncIntoBodyOnlyDestination|TestReplicate_DestinationConflict_ConcurrentWriteDuringReplicationRejectedSafely|TestReplicate_DestinationConflict_AbsentBecomesPresentDuringReplication|TestReplicateNamespace_DestinationConflictOneObjectFailsOthersSucceed)$' -count=1 -timeout=225s
run_phase race ../raw/race.log go test -race -short -v -run '^(TestMA2593DescriptorProjection|TestAuthoritySyncIntoBodyOnlyDestination|TestReplicate_DestinationConflict_ConcurrentWriteDuringReplicationRejectedSafely|TestReplicate_DestinationConflict_AbsentBecomesPresentDuringReplication)$' -count=1 -timeout=180s
test "$(grep -c 'MA2593 size_mib=' ../raw/focus.log)" = 30
printf '0\n' >../run.exit
