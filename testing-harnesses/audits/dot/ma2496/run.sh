#!/bin/bash
set -euo pipefail
cd "$(dirname "$0")/.."; d="$(dirname "$PWD")"
exec 9>native-stage-0329.lock; flock -w 1800 9
[ ! -f ma2496/run.exit ] || exit 0
for id in 2473 2474 2491;do test "$(cat ma$id/run.exit)" = 0;done
tmp="$(mktemp -d /tmp/zeros3-build.XXXXXX)"; trap 'rm -rf -- "$tmp"' EXIT
export TMPDIR="$PWD/ma2496/tmp" GOTMPDIR="$tmp" GOTOOLCHAIN=local GOCACHE="$d/cache" PATH="$d/toolchain/go/bin:$PATH" GOMAXPROCS=2 GOGC=72 GOMEMLIMIT=3000MiB GOFLAGS="-p=1 -buildvcs=false"
. ./run-tools/run_phase.sh
base="$PWD/recovery-df84-85-1e83878"
test "$(git hash-object "$base/zeros3.go")" = 2c3f5c89579a6155faf6cfce667ff9c952576f7e
for f in "$base"/{go.mod,*_test.go}; do ln -sf "$f" ma2496/src/; done
rm -f ma2496/src/zeros3.go
cp "$base/zeros3.go" ma2496/src/
cp ma2474/ma2474_test.go ma2491/ma2491_test.go ma2496/src/
for f in ma2473/df84-85-sync-descriptor-plan.patch ma2474/df84-85-sync-skip-roster.patch ma2491/df84-85-sync-large-exact-commit-rows.patch;do
 patch --batch --fuzz=0 -d ma2496/src -p1 <"$f"
done
(cd ma2496/src; git hash-object zeros3.go; sha256sum zeros3.go)>ma2496/raw/candidate.hashes
(diff -u --label a/zeros3.go --label b/zeros3.go "$base/zeros3.go" ma2496/src/zeros3.go || [[ $? == 1 ]]) >ma2496/df84-85-sync-metadata-wire-bundle.patch
cp "$base/zeros3.go" "$tmp/"
patch --batch --fuzz=0 -d "$tmp" -p1 <ma2496/df84-85-sync-metadata-wire-bundle.patch
cmp "$tmp/zeros3.go" ma2496/src/zeros3.go
cd ma2496/src
export AUDIT_INPUT_KEY="$(go version);$(sha256sum zeros3.go zeros3_test.go ma2474_test.go ma2491_test.go);$GOMAXPROCS"
run_phase focus ../raw/focus.log go test -short -v -run '^Test(MA2474UnchangedSignedPlanKeepsWire|MA2491LargeSignedCommitExactEncoding|Sync_CDCEquivalenceWithOrdinaryPut|Replicate_DuplicateDigestReferencesTransferOnce|Replicate_SourceDescriptor_EmptyObjectEndToEnd|DryRun_PredictionMatchesActualExecution_Recursive|BulkRestore_UsesBulkAcrossServers|BulkReplicate_NewToNewUsesBulkAndCollapsesRequests)$' -count=1 -timeout=210s
test "$(grep -c '^--- PASS:' ../raw/focus.log)" = 8
run_phase race ../raw/race.log go test -race -short -v -run '^Test(MA2474UnchangedSignedPlanKeepsWire|MA2491LargeSignedCommitExactEncoding|Sync_LocalMutationDuringConcurrentUploadStillDetected)$' -count=1 -timeout=210s
test "$(grep -c '^--- PASS:' ../raw/race.log)" = 3
printf '0\n' >../run.exit
