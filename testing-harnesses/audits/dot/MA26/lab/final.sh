#!/usr/bin/env bash
set -euo pipefail
repo=$1
go=$2
flags=$3
pin=923d85ad260e35c603cdb0a66255267dc7682605
export GOMAXPROCS=4
export PATH="$(dirname "$go"):$PATH"
export GIT_DIR="$(git -C "$repo" rev-parse --absolute-git-dir)"
export ZEROS3_BINCACHE="$PWD/historical"
mkdir -p native-final raw "$ZEROS3_BINCACHE"
git -C "$repo" archive "$pin" -- '*.go' go.mod |tar -xf - -C native-final
python3 variants.py base.go.txt native-final/zeros3.go "$flags"
python3 oracle.py
cp oracle_test.go ma26_{test,http_test,live_test}.go native-final/
"$(dirname "$go")/gofmt" -w native-final/{zeros3.go,oracle_test.go,ma26_test.go,ma26_http_test.go,ma26_live_test.go}
normal='^Test(MA26(SnapshotExact|SignedCatalog|JournalExact|LiveAppendReceipt)|SnapshotCreate_(OneObject|EmptyPrefix_WholeBucket|EmptyBucketZeroObjects|ManyObjects|WeirdKeys|PrefixScoping|CapturedRootsMatchLiveManifest|ConcurrentPutsDuringCaptureYieldsCoherentSnapshot)|SnapshotList_(MultipleSnapshotsOrderedByID|EmptyStore)|SnapshotShow_(EntriesOmittedByDefault|UnknownID)|SnapshotRestore_(OneObject|NestedPrefix|WeirdKeys|MetadataAndContentTypePreserved|SourceMutatedAfterSnapshot_RestoresOldVersion|ResumeMatchingPriorRestoreIsNoOp|DeepVerifyGreenAfterRestore)|FB02_(SnapshotDescribeAndRestoreEquivalence|SnapshotSessionDescribeEqualsFresh))$'
race='^Test(MA26(SnapshotExact|SignedCatalog|JournalExact|LiveAppendReceipt)|SnapshotCreate_ConcurrentPutsDuringCaptureYieldsCoherentSnapshot|SnapshotList_MultipleSnapshotsOrderedByID|SnapshotRestore_MetadataAndContentTypePreserved|FB02_SnapshotDescribeAndRestoreEquivalence)$'
(cd native-final; "$go" test -v -run "$normal" -count=1 -timeout=6m .) >raw/final.focused.log 2>&1
(cd native-final; "$go" test -race -v -run "$race" -count=1 -timeout=6m .) >raw/final.race.log 2>&1
"$go" build -trimpath -o final-standalone native-final/zeros3.go >raw/final-standalone.log 2>&1
