#!/usr/bin/env bash
set -euo pipefail
export GOMAXPROCS=4
normal='^Test(MA22|Inspect_(RepeatedChunkIDs_ExactDedup|WeirdKeys|CurrentVersionSemantics|ObjectUniqueInStore_SolelyReachable|TwoKeysIdenticalContent_FullySharedElsewhere|PartialChunkSharing_ExactSplit|CopyObjectSharing|ForkSharing_BeforeAndAfter|ForkThenLocalizedMutation_HistoricalRootStillShares|RetainedVersionSharing|SnapshotPinnedSharing_SurvivesLiveDeletion|DeletionChangesReachabilityCorrectly|GCDoesNotChangeValidReportedSemantics|ReadOnly_NoStoreMutation)|Sync_(CDCEquivalenceWithOrdinaryPut|UnmodifiedFileCommitsNormally|ConflictUnchangedDestinationCommitsCleanly)|SyncNegotiate_(ZeroMissing|OneMissingAmongMany|AllMissing|SomeMissing|DuplicatedDigestsReportedOnce|BatchSizeBoundary|MultiBatchViaClient|NeverMutatesStore)|RunTransferWorkers_|FB02_(PeerResponsesAreBounded|SnapshotSessionDescribeEqualsFresh|SnapshotSessionRestoreDecodesOnce|SnapshotSessionBounds|CommitIfUnchanged|ConcurrentIfUnchangedCommits))'
race='^Test(MA22(RootQueryParity|ScanParity|WorkerSerial|PeerReadParity|SnapshotIndexParity|NegotiateParity|MultipartRootParity|DenseParity)|Inspect_(SnapshotPinnedSharing_SurvivesLiveDeletion|TwoKeysIdenticalContent_FullySharedElsewhere)|SyncNegotiate_DuplicatedDigestsReportedOnce|RunTransferWorkers_(BoundedConcurrency|CancelOnErrorStopsUnstartedWork|ExternalContextCancellationSkipsEveryItem)|FB02_(SnapshotSessionDescribeEqualsFresh|ConcurrentIfUnchangedCommits))$'
case "$1" in
    normal) printf '%s\n' "$normal";;
    race) printf '%s\n' "$race";;
    *) "$1" -test.v -test.timeout=6m -test.run "$normal";;
esac
