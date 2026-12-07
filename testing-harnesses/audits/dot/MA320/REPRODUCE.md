Use MA321 raw zeros3.go SHA-256 fae1544182e34b4fcb186709836271eaf55d7b5843e6eef4a14a2e2821b370bc.
Apply selected.patch for 0a5a4d028bfb704398059af1a1c214651f43105a234febd4f405d1b40a0a05a5.
Alternatively use before-sync-rebase.patch on MA313 for the identical hunk
in the recorded first gates (result 90538b9005f6fe50ac067830ad6d21ea21f3c6e41ed96e0bdfb8d76c22483acd).
Copy code/*_test.go. Go 1.27; timing GOMAXPROCS=1 on CPU 5, gates GOMAXPROCS=2
on CPUs 0,1; GOGC=73, ext4 and root testdata/p7.

    go test -v -count=1 -run '^TestMA320' zeros3.go ma320_stock_test.go ma320_test.go ma320_pack_test.go
    go test -short -v -count=1 -run '^Test(MA320ChangingCodedModel|DF23LZRCRoundTrip|DF23Native(ColdRoundTrip|PricedByDeflate)|DF29LZRCFrameRoundTrip)$' .
    go test -race -short -v -count=1 -run '^Test(MA320ChangingCodedModel|DF23LZRCRoundTrip)$' .
    go test -short -v -count=1 -run '^Test(MA320ChangingCodedModel|DF23NativeColdRoundTrip|Sync_CDCEquivalenceWithOrdinaryPut)$' .
    go vet zeros3.go
    go build zeros3.go

Payload arms 0,2 stock; 1 snapshot. All timing includes original native pack
payload assembly, not fsync or network. The library log is a separate fixture.
