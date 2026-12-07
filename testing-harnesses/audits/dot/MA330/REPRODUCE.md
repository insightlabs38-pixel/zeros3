Start from MA329 raw e086fe9ddd2155ae21de4d8dcdf08d0d39fd80fa5620e217145f04d1cbf27539.
Apply selected.patch to get 88079eff84c51c4960ceacc5d57d5161b9d845844989f85d0888c0edfd820dc6.
Use real Git objects for legacy cross-implementation tests (or GIT_DIR pointing to the existing checkout). Go 1.27, Linux ext4, GOGC=73, GOMAXPROCS=2; benchmark cores 5,6.

Compile stock and selected test binaries in separate directories from zeros3.go and code/ma330_noop_test.go. Run both with `-test.v -test.run '^TestMA330EquivalentAndReused$'` in alternating stock/selected/stock-repeat and stock-repeat/selected/stock order. Label runs in e2e.log with round and arm. TSV: `python3 code/aggregate.py raw`.

    go test -short -v -count=1 -run '^Test(MA330|MA329|DryRun_|Replicate_|ReplicateNamespace_|BulkRestore_|AuthorityClosureSyncReplication|AuthorityReplicationToNewAndOldDestinations|SnapshotRestore_)' .
    go test -short -race -v -count=1 -run '^Test(MA330|MA329|DryRun_(SingleObject|Recursive|PredictionMatchesActualExecution)|Replicate_(DestinationConflict|SourceOverwritten)|BulkRestore_|AuthorityClosureSyncReplication|AuthorityReplicationToNewAndOldDestinations|SnapshotRestore_(OneObject|ZeroNewCASPayload|MetadataAndContentTypePreserved|ResumeMatchingPriorRestoreIsNoOp))' .
    go vet zeros3.go
    go build zeros3.go
