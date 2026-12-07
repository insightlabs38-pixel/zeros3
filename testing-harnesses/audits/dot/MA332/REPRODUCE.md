Apply selected.patch to MA331 raw a1e38ecbf9b39003a996c9f16028f77d7048b2c53e52d9ba1998bcbc538fd89d; resulting zeros3.go SHA-256 116c4c1ff7a7f0f45772529a3b515144d28931f7af0eea299346683c6ade8db4. Go 1.27, ext4, GOGC=73, GOMAXPROCS=2, affinity 5,6 for timing.
Compile ma330_noop_test.go with MA330 (full destination), MA331 (projected, still fully materialized) and MA332 (compact verified manifest). Run four alternating rounds of full/stock/candidate/stock-repeat and its reverse; stock-repeat is identical to stock. Then run `python3 code/aggregate.py raw`; the grouped TSV retains within-launch medians and the merged TSV pools matched cells. Use the MA331 projection test for direct isolated sizes and the four-region signed confirmation commands below with real Git metadata for historical peer tests.

    go test -v -count=1 -run '^TestMA331IdentityProjection$' zeros3.go ma331_projection_test.go
    go test -short -v -count=1 -run '^Test(MA332|MA331|MA330|MA329|DryRun_|Replicate_(DestinationConflict|SourceOverwritten|DryRun)|ReplicateNamespace_|BulkRestore_|AuthorityClosureSyncReplication|AuthorityReplicationToNewAndOldDestinations|SnapshotRestore_)' .
    go test -short -race -v -count=1 -run '^Test(MA332|MA331|Replicate_(DestinationConflict|SourceOverwritten)|BulkRestore_|AuthorityClosureSyncReplication|AuthorityReplicationToNewAndOldDestinations|SnapshotRestore_(OneObject|ZeroNewCASPayload|MetadataAndContentTypePreserved|ResumeMatchingPriorRestoreIsNoOp))' .
    go vet zeros3.go
    go build zeros3.go
