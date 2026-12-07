MA313 base raw SHA-256 e8a981fc1e68c6324ddc4e607abb10552a435ec7d039bbc88a99f46e458bc598.
Apply patches/selected.patch for raw result fae1544182e34b4fcb186709836271eaf55d7b5843e6eef4a14a2e2821b370bc.
Copy code/*_test.go to root; Go 1.27, ext4, CPU timing on core 5 GOMAXPROCS=1,
native gates on cores 3,4 GOMAXPROCS=2, GOGC=73, '-p=1 -buildvcs=false'.

    go test -v -count=1 -run '^TestMA321NativeScan$' zeros3.go ma321_stock_test.go ma321_scan_test.go
    go test -short -v -count=1 -run '^TestSync_(CDCEquivalenceWithOrdinaryPut|M6ADemonstrationFixture|LocalMutationDuringOperationAborts|UnmodifiedFileCommitsNormally|RepeatedFullSyncOfIdenticalContentUploadsNothing|ServerRestartAfterPartialUploadThenResume)$' .
    go test -race -short -v -count=1 -run '^TestSync_(CDCEquivalenceWithOrdinaryPut|M6ADemonstrationFixture|LocalMutationDuringOperationAborts|UnmodifiedFileCommitsNormally|RepeatedFullSyncOfIdenticalContentUploadsNothing|ServerRestartAfterPartialUploadThenResume)$' .
    go vet zeros3.go
    go build zeros3.go

Timing arms 0 and 2 stock; 1 uses the borrowed view and returns the pool.
