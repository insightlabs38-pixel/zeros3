MA307 qualified base raw SHA-256 596442493f41b2bbb5f75cf73bff3b4d679da117a4ad7a9053a656b7cc611b0a.
Apply patches/selected.patch for 501348cdf8066cb3670bdea01c2b04a512a22ffc4998aebab77f0535d11b0efb.
Timing used the identical unregistered-directory hunk before its MA307
ordered-scan rebase; replay the same arm comparator against this composed source.
Copy code/*_test.go to the repository root (Linux ext4).
Go 1.27, GOFLAGS='-p=1 -buildvcs=false', GOGC=73, GOMAXPROCS=2, CPUs 0,1.

    go test -short -v -count=1 -run '^TestMA308UntrackedPhysical$' .
    go test -short -v -count=1 -run '^Test(MA308FailedUntrackedRetriedOnlyAsNeeded|MA307HandlePhysicalBound|DF23DiskCache(Corruption|Eviction|Restart|Torn))$' .
    go test -race -short -v -count=1 -run '^Test(MA308FailedUntrackedRetriedOnlyAsNeeded|MA307HandlePhysicalBound|DF23DiskCache(Corruption|Eviction|Restart|Torn))$' .
    go vet zeros3.go
    go build zeros3.go

Arm 1 the directory cursor; 0 and 2 the stock eviction of untracked files.
