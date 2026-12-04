#!/usr/bin/env bash
set -euo pipefail
repo=$1
go=$2
flags=$3
pin=923d85ad260e35c603cdb0a66255267dc7682605
export GOMAXPROCS=4
mkdir -p final logs historical
git -C "$repo" archive "$pin" -- '*.go' go.mod |tar -xf - -C final
python3 variants.py base.go.txt final/zeros3.go "$flags"
python3 oracle.py base.go.txt final/zeros3.go final/ma24_oracle_test.go
cp ma24_test.go ma24_native_test.go final/
"$(dirname "$go")/gofmt" -w final/{zeros3.go,ma24_oracle_test.go,ma24_test.go,ma24_native_test.go}
export GIT_DIR="$(git -C "$repo" rev-parse --absolute-git-dir)"
export PATH="$(dirname "$go"):$PATH"
export ZEROS3_BINCACHE="$PWD/historical"
export MA24_PROJECT_PATHS="$PWD/project-paths.txt"
expr='^Test(MA24(AuthorityCounters|Projection.*)|FB16ProjectionRandomized|FB16ProjectionWireScale|FB16SignedProjectionReplication|DryRun_(SingleObject_(AllChunksMissing|AllChunksPresent_AlreadyEquivalent|PartialOverlap_ExactAccounting|DestinationConflict|EmptyObject|DuplicateChunkReferences|WeirdKeys)|Recursive_(EmptyPrefix|SeveralObjectsAndCrossObjectReuse|PartialConflicts)|PredictionMatchesActualExecution(_Recursive)?|ReadOnly_FullStoreFingerprintUnchanged)|Repair_HealthyStoreNoFindings|Repair_HealthyChunkNeverRewritten|AuthorityClosureSyncReplication|AuthorityReplicationToNewAndOldDestinations|BulkReplicate_NewToNewUsesBulkAndCollapsesRequests)$'
(cd final; "$go" test -count=1 -timeout=5m -v -run "$expr" .) >logs/final.focused.log 2>&1
race='^Test(MA24Projection(HashExact|Promotion|AuthenticPaths)|FB16SignedProjectionReplication|FB16ProjectionRandomized|DryRun_Recursive_SeveralObjectsAndCrossObjectReuse|DryRun_ReadOnly_FullStoreFingerprintUnchanged|Repair_HealthyStoreNoFindings|MA24AuthorityCounters|BulkReplicate_NewToNewUsesBulkAndCollapsesRequests)$'
(cd final; "$go" test -race -count=1 -timeout=5m -v -run "$race" .) >logs/final.race.log 2>&1
"$go" build -trimpath -o "$PWD/final-standalone" final/zeros3.go >logs/final.standalone.log 2>&1
