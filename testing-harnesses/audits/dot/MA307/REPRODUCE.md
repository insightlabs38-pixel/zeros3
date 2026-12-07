Qualified overlay base is MA306 on closed DF47, raw zeros3.go
034819f2c410dbee7e485faf9e515eff47ca91b65ef6fd6ffe0170563cad1a73.
Apply patches/selected.patch for 596442493f41b2bbb5f75cf73bff3b4d679da117a4ad7a9053a656b7cc611b0a.
The identical eviction hunk was timed on MA304, before the disjoint MA306
listing projection was rebased. Copy code/*_test.go to root.

    go test -short -v -count=1 -run '^TestMA307' .
    go test -short -v -count=1 -run '^Test(MA307(EvictBoundaries|HandlePhysicalBound)|DF23DiskCache(Corruption|Eviction|Restart|Torn))$' .
    go test -race -short -v -count=1 -run '^Test(MA307(EvictBoundaries|HandlePhysicalBound)|DF23DiskCache(Corruption|Eviction|Restart|Torn))$' .
    go test -short -v -count=1 -run '^TestF12RemoteDiskCacheHandleBound$' .  # known logical expectation, before and after
    go vet zeros3.go
    go build zeros3.go

Go 1.27, GOFLAGS='-p=1 -buildvcs=false', GOGC=73, GOMAXPROCS=2,
CPUs 3,4; local ext4 temp root. Timing arms 0,2 stock; 1 candidate.
