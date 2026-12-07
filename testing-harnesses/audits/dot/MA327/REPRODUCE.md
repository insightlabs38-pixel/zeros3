Use MA323 raw zeros3.go SHA-256 db23e529809bddab2563d7bbe4584acd71f9b13bae19941f8a256623d87630f4.
Apply selected.patch for 13f48a67a6ee88f85431d7feacfe98c7da4b24705a96678134ed1e7a60c8d962.
Copy code/*_test.go. Go 1.27, GOMAXPROCS=2, GOGC=73, CPUs 5,6 (lab) or 3,4
(native gates), ext4. For exact initial timing receipt use initial-comparator.patch.

    go test -v -count=1 -run '^TestMA327' zeros3.go ma327_stock_test.go ma327_hash_test.go
    go test -short -v -count=1 -run '^Test(MA327(BodyProofHeader|SignedLocalUpload)|MA323SignedSparseTransfers|Sync_(LocalMutationDuringOperationAborts|UnmodifiedFileCommitsNormally)|BulkSync_(UsesBulkAndMatchesV1Stats|ChunkChangedAfterScanIsNeverSent)|Replicate_EndToEnd_NewDestinationOrdinaryObject)$' .
    go test -race -short -v -count=1 -run '^Test(MA327BodyProofHeader|MA323SignedSparseTransfers|Sync_UnmodifiedFileCommitsNormally|BulkSync_UsesBulkAndMatchesV1Stats)$' .
    go vet zeros3.go
    go build zeros3.go

Arms 0,2 old repeated-hash path, 1 computed-digest reuse. End-to-end
readback is not timed. Read request buffers remain owned as before.
