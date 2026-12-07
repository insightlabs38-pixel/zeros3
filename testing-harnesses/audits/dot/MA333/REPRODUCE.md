Start from MA332 raw zeros3.go SHA-256 116c4c1ff7a7f0f45772529a3b515144d28931f7af0eea299346683c6ade8db4.
Apply selected.patch for 0440acc96dae0b662a2cbe6051722797e9ae1506153fc5d40245a2483bc483f7.
Go 1.27 Linux, GOGC=73, GOMAXPROCS=2, ext4, P2, benchmark CPU affinity 5,6.

    go test -v -count=1 -run '^TestMA333NativeProjection$' zeros3.go ma331_projection_test.go ma333_batch_projection_test.go
    go test -v -count=1 -run '^TestMA333ProjectedBatchKeepsResponseBudget$' zeros3.go ma331_projection_test.go ma333_batch_projection_test.go
    go test -short -v -count=1 -run '^Test(MA333|MA332|MA331|FB08NativeNamespaceThousandObjects|DryRun_|Replicate_(DestinationConflict|SourceOverwritten|DryRun)|ReplicateNamespace_|BulkRestore_|AuthorityClosureSyncReplication|AuthorityReplicationToNewAndOldDestinations)' .
    go test -short -race -v -count=1 -run '^TestMA333NativeProjection$' .
    go vet zeros3.go
    go build zeros3.go

MA333 log columns: occurrences per existing object, round, arm (0/2 full, 1 projection), elapsed ns, cumulative allocated bytes, measured JSON bytes. Older histories for compatibility gates are read from original Git repo. No external networking.
