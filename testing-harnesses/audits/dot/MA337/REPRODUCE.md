Use MA336 raw zeros3.go SHA-256 864fb4be1977c7fdc7cf70ac6a5f4bffd134faaa2f547997077b83f0b2fdd849. Apply selected.patch for 287fc8f536064721f1ebe63f7a6905558dc2d5a16dbfc05222e2b570d7387a53. The alternative simple-lower.patch produces 36a364088ba584f7deda2e9fc5a226c758e4edbf1a84988375db0f38f6ede5ab when applied independently to MA336; do not combine patches.

    go test -v -count=1 -run '^TestMA337' zeros3.go ma337_digest_test.go
    go test -run '^$' -bench '^BenchmarkMA337Digest$' -benchtime=150ms -count=5 zeros3.go ma337_digest_test.go
    go test -short -race -v -count=1 -run '^Test(MA337|MA336|MA333NativeProjection|MA331IdentityProjection|Bulk(Sync|Restore)_|Sync_(Negotiate|Commit|Missing|LocalMutation)|AuthorityClosureSyncReplication)' .
    go vet zeros3.go
    go build zeros3.go

Use ordinary Go 1.27, P2, GOGC=73, local ext4 and affinity 5,6 for timing. Signed-window reference harness is code/ma334_window_test.go compiled separately against MA336, simple-lower and selected; rotate stock/lower/optimized/stock-repeat over three runs. Label setup lines by round and arm and aggregate with code/aggregate.py. In the unchanged stock 'repeat' lane the same binary runs again.
