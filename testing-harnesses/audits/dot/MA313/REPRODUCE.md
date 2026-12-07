Base MA308 raw zeros3.go SHA-256 501348cdf8066cb3670bdea01c2b04a512a22ffc4998aebab77f0535d11b0efb.
Selected local-only patch output e8a981fc1e68c6324ddc4e607abb10552a435ec7d039bbc88a99f46e458bc598.

Benchmark: apply branchless-preview.patch; copy either code/first or
code/confirmation (not both) for its comparator.
    go test -v -count=1 -run '^TestMA313' zeros3.go ma313_stock_test.go ma313_direct_test.go

Clean candidate: instead apply selected.patch and copy code/selected/*_test.go into full repository.
    go test -short -v -count=1 -run '^Test(MA313(ExactArithmetic|SelectedBlockExact)|DF23LZRC(RoundTrip|RefusesDamage)|DF23Native(ColdRoundTrip|Damage|RemoteSpans)|DF29LZRCFrame(RoundTrip|RejectsMalformed))$' .
    go test -race -short -v -count=1 -run '^Test(MA313(ExactArithmetic|SelectedBlockExact)|DF23LZRC(RoundTrip|RefusesDamage)|DF23Native(ColdRoundTrip|Damage|RemoteSpans)|DF29LZRCFrame(RoundTrip|RejectsMalformed))$' .
    go vet zeros3.go
    go build zeros3.go

Go 1.27, GOGC=73, GOFLAGS='-p=1 -buildvcs=false'. Timing GOMAXPROCS=1 on CPU 5;
qualification GOMAXPROCS=2 on 3,4, local ext4. Arms 0,2 stock; 1 borrow-mask;
3 local branch in primitive and confirmation receipts. Full original
native first comparison has only arms 0,1,2.
