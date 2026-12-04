#!/usr/bin/env bash
set -euo pipefail
repo=$(realpath "$1"); go=$(realpath "$2"); work=$(realpath -m "$3")
here=$(cd "$(dirname "$0")" && pwd)
pin=923d85ad260e35c603cdb0a66255267dc7682605
export GOMAXPROCS=4
pattern='^Test(MA15|Stats_|Verify_|P3_ReachabilityMatchesReference_(Healthy|Damage)|P3_ManifestJudgementMatchesReference|P3_GCFailsClosedOnCorruptManifest|GC_(DryRunDeletesNothing|ExclusivityRefusesWhileStoreInUse|MultipartSurvivesGC_ThenCompletes|AbortedMultipartBecomesCollectible)|SnapshotGC_(MultipleSnapshotsSharingChunks_DeleteOneKeepsOther|PinsContentWithNoOtherRoot|NoSnapshotsUnchangedBehavior)|Pack_StatsAndVerifyReportPhysicalLayout|Multipart_DeepVerifyAfterCompletion|Concurrency_StatsDuringWrites)'
mkdir -p "$work"
git -C "$repo" worktree add -q --detach "$work/engine" "$pin"
cd "$work/engine"
cp "$here"/ma15{,_roots}_test.go .
for side in base stack; do
 if [[ "$side" == stack ]]; then
   for p in "$here"/../patches/*.patch; do
     if [[ "$p" == */directroots.patch && ${MA15_PICK_DIRECT:-0} != 1 ]]; then continue; fi
     git apply --check "$p"; git apply "$p"
   done
 fi
 {
  "$go" version
  sha256sum zeros3.go
  "$go" test -c -o "$work/suite.test" .
  "$work/suite.test" -test.v -test.timeout=5m -test.run "$pattern"
 } > "$work/$side.log" 2>&1
done
"$go" test -race -count=2 -timeout=4m -v -run '^Test(MA15(RootCallbacksAndLayout|LivingAndOrphans|Digest|Parts)|Concurrency_StatsDuringWrites)$' . > "$work/race.log" 2>&1
