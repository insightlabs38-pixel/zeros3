MA322 base raw zeros3.go SHA-256 ba010be617a9d7c255a49778053e1af24e1d5fb8e6df27d7b8a498f07d834f3f.
Apply selected.patch for db23e529809bddab2563d7bbe4584acd71f9b13bae19941f8a256623d87630f4.
Copy code/*_test.go. Timing Go 1.27, GOMAXPROCS=1 on CPU 5, ext4.
Clean qualification uses CPUs 3,4 with GOMAXPROCS=2.

    go test -v -count=1 -run '^TestMA323' zeros3.go ma323_stock_test.go ma323_queue_test.go
    go test -short -v -count=1 -run '^Test(MA323(SignedSparseTransfers|EmptyTransferPairs)|MA322LocalFirstOffsetOnBothTransports|Sync_(RepeatedFullSyncOfIdenticalContentUploadsNothing|LocalMutationDuringOperationAborts)|BulkSync_(UsesBulkAndMatchesV1Stats|ChunkChangedAfterScanIsNeverSent))$' .
    go test -race -short -v -count=1 -run '^Test(MA323SignedSparseTransfers|MA322LocalFirstOffsetOnBothTransports|BulkSync_UsesBulkAndMatchesV1Stats)$' .
    go vet zeros3.go
    go build zeros3.go

Arms 0 and 2 v1 stock, 1 v1 candidate, 3 bulk stock, 4 bulk candidate.
Initial component run used the identical hunk before the disjoint MA320 merge.
