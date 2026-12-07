Use MA327 raw zeros3.go SHA-256 13f48a67a6ee88f85431d7feacfe98c7da4b24705a96678134ed1e7a60c8d962.
Apply selected.patch for dc1a7103f8238e685c5e6cb096649053142d29251c5b7e872b045f1f68e61ccd.
Copy code/selected into repository. Initial preview uses initial-unconditional.patch
and code/initial. Go 1.27, P2, GOGC=73, local ext4; timing CPUs 5,6, root gates 3,4.

    go test -v -count=1 -run '^TestMA328' zeros3.go ma328_stock_test.go ma328_pool_test.go
    go test -race -v -count=1 -run '^TestMA328ResponseBeforeRequestBodyCloses$' zeros3.go ma328_stock_test.go ma328_pool_test.go
    go test -short -v -count=1 -run '^Test(MA328(ResponseBeforeRequestBodyCloses|SignedLocalUpload)|MA327BodyProofHeader|MA323SignedSparseTransfers|Sync_(LocalMutationDuringOperationAborts|UnmodifiedFileCommitsNormally)|BulkSync_UsesBulkAndMatchesV1Stats)$' .
    go test -race -short -v -count=1 -run '^Test(MA328ResponseBeforeRequestBodyCloses|MA323SignedSparseTransfers|Sync_LocalMutationDuringOperationAborts|BulkSync_UsesBulkAndMatchesV1Stats)$' .
    go vet zeros3.go
    go build zeros3.go

Arms 0,2 stock; 1 candidate. Allocation values are cumulative, not peak
resident storage; no network-provider measurement.
