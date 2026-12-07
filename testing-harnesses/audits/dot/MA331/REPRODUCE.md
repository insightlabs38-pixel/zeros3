Use MA330 raw zeros3.go SHA-256 88079eff84c51c4960ceacc5d57d5161b9d845844989f85d0888c0edfd820dc6, then apply selected.patch. Go 1.27, Linux ext4, GOGC=73, GOMAXPROCS=2; timing CPUs 5,6. Successful request comparison runs full, projected and full again, rotated across five rounds.

    go test -v -count=1 -run '^TestMA331IdentityProjection$' zeros3.go ma331_projection_test.go
    go test -short -v -count=1 -run '^Test(MA331|MA330|MA329|DryRun_|Replicate_(DestinationConflict|SourceOverwritten|DryRun)|ReplicateNamespace_|BulkRestore_|AuthorityClosureSyncReplication|AuthorityReplicationToNewAndOldDestinations|SnapshotRestore_)' .
    go test -short -race -v -count=1 -run '^Test(MA331|Replicate_(DestinationConflict|SourceOverwritten)|BulkRestore_|AuthorityClosureSyncReplication|AuthorityReplicationToNewAndOldDestinations|SnapshotRestore_(OneObject|ZeroNewCASPayload|MetadataAndContentTypePreserved|ResumeMatchingPriorRestoreIsNoOp))' .
    go vet zeros3.go
    go build zeros3.go

Use verified historical Git objects for legacy server compatibility. Copy both Go tests to the real tree for root-suite runs; the fail-closed case uses existing tamperManifest helper. MA331 log columns: occurrences, round, arm (0/2 full), wall ns, cumulative allocated bytes, actual JSON response body bytes.
