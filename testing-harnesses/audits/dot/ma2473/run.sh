#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2473/run.exit ] || exit 0
test "$(cat lr739/run.exit)" = 0
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2473/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df84-85-1e83878"
test "$(git hash-object "$base/zeros3.go")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2473/src/; done
rm -f ma2473/src/zeros3.go
cp "$base/zeros3.go" ma2473/src/
python3 ma2473/generate.py ma2473/src/zeros3.go
gofmt -w ma2473/src/zeros3.go
(cd ma2473/src; git hash-object zeros3.go; sha256sum zeros3.go) >ma2473/raw/candidate.hashes
(diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma2473/src/zeros3.go || [[ $? == 1 ]]) >ma2473/df84-85-sync-descriptor-plan.patch
cp "$base/zeros3.go" "$tmp/"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2473/df84-85-sync-descriptor-plan.patch
cmp "$tmp/zeros3.go" ma2473/src/zeros3.go
cd ma2473/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^Test(Sync_CDCEquivalenceWithOrdinaryPut|Sync_ResumeAfterPartialPriorUpload|Sync_LocalMutationDuringOperationAborts|Replicate_EndToEnd_NewDestinationOrdinaryObject|Replicate_SourceDescriptor_EmptyObjectEndToEnd|Replicate_Negotiate_MixedPartialReuseExactStats|Replicate_Stats_DuplicateChunkReferencesNotDoubleCounted|Replicate_DuplicateDigestReferencesTransferOnce|BulkSync_UsesBulkAndMatchesV1Stats|BulkReplicate_NewToNewUsesBulkAndCollapsesRequests|BulkRestore_UsesBulkAcrossServers)$' -count=1 -timeout=205s
test "$(grep -c '^--- PASS:' ../raw/focus.log)" = 11
run_phase race ../raw/race.log go test -race -short -v -run '^Test(Replicate_WorkerCountsProduceByteIdenticalStats|Sync_LocalMutationDuringConcurrentUploadStillDetected|BulkRestore_UsesBulkAcrossServers)$' -count=1 -timeout=205s
test "$(grep -c '^--- PASS:' ../raw/race.log)" = 3
printf '0\n' >../run.exit
