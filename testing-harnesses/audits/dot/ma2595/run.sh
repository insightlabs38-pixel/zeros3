#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock;flock -w 1800 9
[ ! -f ma2595/run.exit ]||exit 0
base="$PWD/ma2508/tmp/base"
test "$(git hash-object "$base/zeros3.go")" = 537af41e4a1f5121cfc9756e4c127202643f7f05
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)";trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2595/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
for f in "$base"/{go.mod,*_test.go};do ln -sf "$f" ma2595/src/;done
python3 ma2595/patch.py "$base/zeros3.go" ma2595/src/zeros3.go
# The dry-run test names the old private field; keep its assertions exact.
rm ma2595/src/zeros3_test.go
sed 's/p\.plan\.ordered/p.desc.Chunks/g' "$base/zeros3_test.go" >ma2595/src/zeros3_test.go

cp ma2595/ma2595_test.go ma2595/src/
gofmt -w ma2595/src/{zeros3,ma2595_test}.go
git hash-object ma2595/src/zeros3.go >ma2595/raw/engine.blob
export AUDIT_INPUT_KEY="$(go version);$(sha256sum ma2595/src/{zeros3,zeros3_test,ma2595_test}.go);$GOMAXPROCS"
cd ma2595/src
run_phase focus ../raw/focus.log go test -short -v -run '^(TestMA2595ReplicaDescriptorReuse|TestDryRun_SingleObject_AllChunksMissing|TestDryRun_SingleObject_DuplicateChunkReferences|TestDryRun_PredictionMatchesActualExecution|TestReplicate_SourceDescriptor_EmptyObjectEndToEnd|TestReplicate_SourceDescriptor_MetadataAndContentTypePreserved|TestReplicate_Stats_DuplicateChunkReferencesNotDoubleCounted|TestReplicate_StatsExactAccounting|TestReplicate_DestinationConflict_ConcurrentWriteDuringReplicationRejectedSafely|TestReplicate_SourceOverwrittenDuringReplicationDoesNotProduceMixedRevision|TestReplicateNamespace_SharedChunksAcrossObjectsAccountingExact|TestAuthoritySyncIntoBodyOnlyDestination)$' -count=1 -timeout=225s
run_phase race ../raw/race.log go test -race -short -v -run '^(TestReplicate_SourceDescriptor_EmptyObjectEndToEnd|TestReplicate_Stats_DuplicateChunkReferencesNotDoubleCounted|TestReplicate_DestinationConflict_ConcurrentWriteDuringReplicationRejectedSafely|TestReplicate_SourceOverwrittenDuringReplicationDoesNotProduceMixedRevision)$' -count=1 -timeout=180s
test "$(grep -c 'MA2595 n=' ../raw/focus.log)" = 90
printf '0\n' >../run.exit
